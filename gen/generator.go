// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	nxos "github.com/netascode/go-nxos"
	"gopkg.in/yaml.v3"
)

const (
	definitionsPath   = "./gen/definitions/"
	providerTemplate  = "./gen/templates/provider.go"
	providerLocation  = "./internal/provider/provider.go"
	objectsTemplate   = "./gen/templates/supported_objects.md.tmpl"
	objectsLocation   = "./templates/guides/supported_objects.md.tmpl"
	changelogTemplate = "./gen/templates/changelog.md.tmpl"
	changelogLocation = "./templates/guides/changelog.md.tmpl"
	changelogOriginal = "./CHANGELOG.md"
)

type t struct {
	path   string
	prefix string
	suffix string
}

var templates = []t{
	{
		path:   "./gen/templates/model.go",
		prefix: "./internal/provider/model_nxos_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/data_source.go",
		prefix: "./internal/provider/data_source_nxos_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/resource.go",
		prefix: "./internal/provider/resource_nxos_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/resource_test.go",
		prefix: "./internal/provider/resource_nxos_",
		suffix: "_test.go",
	},
	{
		path:   "./gen/templates/data-source.tf",
		prefix: "./examples/data-sources/nxos_",
		suffix: "/data-source.tf",
	},
	{
		path:   "./gen/templates/resource.tf",
		prefix: "./examples/resources/nxos_",
		suffix: "/resource.tf",
	},
	{
		path:   "./gen/templates/import.sh",
		prefix: "./examples/resources/nxos_",
		suffix: "/import.sh",
	},
	{
		path:   "./gen/templates/import-by-string-id.tf",
		prefix: "./examples/resources/nxos_",
		suffix: "/import-by-string-id.tf",
	},
	{
		path:   "./gen/templates/import-by-identity.tf",
		prefix: "./examples/resources/nxos_",
		suffix: "/import-by-identity.tf",
	},
}

type YamlConfig struct {
	Name              string                 `yaml:"name"`
	ClassName         string                 `yaml:"class_name"`
	Dn                string                 `yaml:"dn"`
	NoDelete          bool                   `yaml:"no_delete"`
	TestTags          []string               `yaml:"test_tags"`
	DsDescription     string                 `yaml:"ds_description"`
	ResDescription    string                 `yaml:"res_description"`
	DocPath           string                 `yaml:"doc_path"`
	Attributes        []YamlConfigAttribute  `yaml:"attributes"`
	ChildClasses      []YamlConfigChildClass `yaml:"child_classes"`
	TfChildClasses    []YamlConfigChildClass `yaml:"-"`
	TestPrerequisites []YamlTest             `yaml:"test_prerequisites"`
	AdditionalTests   []string               `yaml:"additional_tests"`
}

type YamlConfigAttribute struct {
	NxosName           string   `yaml:"nxos_name"`
	TfName             string   `yaml:"tf_name"`
	Type               string   `yaml:"type"`
	Id                 bool     `yaml:"id"`
	Mandatory          bool     `yaml:"mandatory"`
	WriteOnly          bool     `yaml:"write_only"`
	Sensitive          bool     `yaml:"sensitive"`
	Description        string   `yaml:"description"`
	Example            string   `yaml:"example"`
	EnumValues         []string `yaml:"enum_values"`
	AllowNonEnumValues bool     `yaml:"allow_non_enum_values"`
	MinInt             int      `yaml:"min_int"`
	MaxInt             int      `yaml:"max_int"`
	Value              string   `yaml:"value"`
	DeleteValue        string   `yaml:"delete_value"`
	SeparateRequest    bool     `yaml:"separate_request"`
	ExcludeTest        bool     `yaml:"exclude_test"`
	RequiresReplace    bool     `yaml:"requires_replace"`
	TestTags           []string `yaml:"test_tags"`
	MinVersion         string   `yaml:"min_version"`
	DocMinVersion      string   `yaml:"-"`
}

type YamlConfigChildClass struct {
	ClassName         string                 `yaml:"class_name"`
	Rn                string                 `yaml:"rn"`
	Type              string                 `yaml:"type"`
	TfName            string                 `yaml:"tf_name"`
	Description       string                 `yaml:"description"`
	DocPath           string                 `yaml:"doc_path"`
	Mandatory         bool                   `yaml:"mandatory"`
	NoDelete          bool                   `yaml:"no_delete"`
	KeepOnDestroy     bool                   `yaml:"keep_on_destroy"`
	Atomic            bool                   `yaml:"atomic"`
	RecreateOnChange  bool                   `yaml:"recreate_on_change"`
	StatusReplace     bool                   `yaml:"status_replace"`
	AutoDeleteOnEmpty bool                   `yaml:"auto_delete_on_empty"`
	SeparateRequest   bool                   `yaml:"separate_request"`
	ExcludeTest       bool                   `yaml:"exclude_test"`
	TestTags          []string               `yaml:"test_tags"`
	MinVersion        string                 `yaml:"min_version"`
	DocMinVersion     string                 `yaml:"-"`
	Attributes        []YamlConfigAttribute  `yaml:"attributes"`
	ChildClasses      []YamlConfigChildClass `yaml:"child_classes"`
	ExampleEntries    []map[string]any       `yaml:"example_entries"`
	TfChildClasses    []YamlConfigChildClass `yaml:"-"`
}

type YamlTest struct {
	Dn           string              `yaml:"dn"`
	ClassName    string              `yaml:"class_name"`
	NoDelete     bool                `yaml:"no_delete"`
	Attributes   []YamlTestAttribute `yaml:"attributes"`
	Children     []YamlTestChild     `yaml:"children"`
	Dependencies []string            `yaml:"dependencies"`
}

type YamlTestChild struct {
	Rn         string              `yaml:"rn"`
	ClassName  string              `yaml:"class_name"`
	Attributes []YamlTestAttribute `yaml:"attributes"`
}

type YamlTestAttribute struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

// DeleteValue returns the Go string literal that is sent for an attribute when it is
// reset, either on destroy or when it is removed from the configuration. This is the
// attribute's delete_value if defined, otherwise the DME unset marker which restores
// the device default.
func DeleteValue(attr YamlConfigAttribute) string {
	if attr.DeleteValue != "" {
		return strconv.Quote(attr.DeleteValue)
	}
	return strconv.Quote("DME_UNSET_PROPERTY_MARKER")
}

// Templating helper function to convert TF name to GO name
func ToGoName(s string) string {
	var g []string

	p := strings.Split(s, "_")

	for _, value := range p {
		g = append(g, strings.Title(value))
	}
	s = strings.Join(g, "")
	return s
}

// Templating helper function to convert string to camel case
func CamelCase(s string) string {
	var g []string

	p := strings.Fields(s)

	for _, value := range p {
		g = append(g, strings.Title(value))
	}
	return strings.Join(g, "")
}

// Templating helper function to convert string to snake case
func SnakeCase(s string) string {
	var g []string

	p := strings.Fields(s)

	for _, value := range p {
		g = append(g, strings.ToLower(value))
	}
	return strings.Join(g, "_")
}

// Templating helper function to return true if id included in attributes
func HasId(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Id {
			return true
		}
	}
	return false
}

func HasWriteOnly(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.WriteOnly && !attr.ExcludeTest {
			return true
		}
	}
	return false
}

func HasSensitiveAttr(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Sensitive {
			return true
		}
	}
	return false
}

func HasSensitiveAttrRecursive(children []YamlConfigChildClass) bool {
	for _, c := range children {
		if HasSensitiveAttr(c.Attributes) {
			return true
		}
		if HasSensitiveAttrRecursive(c.ChildClasses) {
			return true
		}
	}
	return false
}

// Templating helper function to support arithmetic addition
func Add(a, b int) int {
	return a + b
}

// Templating helper function to collect child class names with doc paths (recursive)
func ChildDocClassNames(children []YamlConfigChildClass) []string {
	var names []string
	for _, c := range children {
		if c.DocPath != "" {
			names = append(names, c.ClassName)
		}
		names = append(names, ChildDocClassNames(c.ChildClasses)...)
	}
	return names
}

// Templating helper function to collect child doc paths (recursive)
func ChildDocPaths(children []YamlConfigChildClass) []string {
	var paths []string
	for _, c := range children {
		if c.DocPath != "" {
			paths = append(paths, c.DocPath)
		}
		paths = append(paths, ChildDocPaths(c.ChildClasses)...)
	}
	return paths
}

// Templating helper function to return import attributes (id)
func ImportAttributes(config YamlConfig) []YamlConfigAttribute {
	attributes := []YamlConfigAttribute{}
	for _, attr := range config.Attributes {
		if attr.Id {
			attributes = append(attributes, attr)
		}
	}
	return attributes
}

// Templating helper function to check if any attribute is testable (not excluded and not write-only)
func HasTestAttrs(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if !attr.ExcludeTest && !attr.WriteOnly {
			return true
		}
	}
	return false
}

// Templating helper function to filter out child classes excluded from tests and examples
func TestChildClasses(children []YamlConfigChildClass) []YamlConfigChildClass {
	var result []YamlConfigChildClass
	for _, c := range children {
		if !c.ExcludeTest {
			result = append(result, c)
		}
	}
	return result
}

// RnHasDynamicSegment returns true if the rn contains a format placeholder ('%').
func RnHasDynamicSegment(rn string) bool {
	return strings.Contains(rn, "%")
}

// SingleEmptyExpr returns a Go expression that is true if none of the attributes and nested child classes of a
// single child class are configured. v is the Go expression holding the data the attributes are flattened into.
func SingleEmptyExpr(v string, c YamlConfigChildClass) string {
	var conds []string
	for _, a := range c.Attributes {
		if a.Value != "" {
			continue
		}
		conds = append(conds, fmt.Sprintf("%s.%s.IsNull()", v, ToGoName(a.TfName)))
	}
	for _, cc := range c.ChildClasses {
		if cc.Type == "list" {
			conds = append(conds, fmt.Sprintf("len(%s.%s) == 0", v, ToGoName(cc.TfName)))
		} else if sub := SingleEmptyExpr(v, cc); sub != "true" {
			conds = append(conds, sub)
		}
	}
	if len(conds) == 0 {
		return "true"
	}
	return "(" + strings.Join(conds, " && ") + ")"
}

// RnFormatArgs generates the Go expression list for fmt.Sprintf arguments
// to build the rn from the id attributes with a given variable prefix.
func RnFormatArgs(prefix string, attributes []YamlConfigAttribute) string {
	var args []string
	for _, attr := range attributes {
		if attr.Id {
			switch attr.Type {
			case "Int64":
				args = append(args, prefix+"."+ToGoName(attr.TfName)+".ValueInt64()")
			case "Bool":
				args = append(args, prefix+"."+ToGoName(attr.TfName)+".ValueBool()")
			default:
				args = append(args, prefix+"."+ToGoName(attr.TfName)+".ValueString()")
			}
		}
	}
	return strings.Join(args, ", ")
}

// ChildRn extracts the child RN from a DN pattern.
// e.g., "sys/bd/bd-[%s]" → "bd-[%s]"
func ChildRn(dn string) string {
	idx := strings.LastIndex(dn, "/")
	if idx == -1 {
		return dn
	}
	return dn[idx+1:]
}

// Templating helper function to create a map from key-value pairs for passing multiple values to {{template}}
func MakeMap(pairs ...interface{}) map[string]interface{} {
	m := make(map[string]interface{})
	for i := 0; i < len(pairs); i += 2 {
		m[pairs[i].(string)] = pairs[i+1]
	}
	return m
}

// Map of templating functions
var functions = template.FuncMap{
	"toGoName":                  ToGoName,
	"camelCase":                 CamelCase,
	"snakeCase":                 SnakeCase,
	"hasId":                     HasId,
	"add":                       Add,
	"childDocClassNames":        ChildDocClassNames,
	"childDocPaths":             ChildDocPaths,
	"hasWriteOnly":              HasWriteOnly,
	"hasSensitiveAttr":          HasSensitiveAttr,
	"hasSensitiveAttrRecursive": HasSensitiveAttrRecursive,
	"importAttributes":          ImportAttributes,
	"hasTestAttrs":              HasTestAttrs,
	"makeMap":                   MakeMap,
	"rnHasDynamicSegment":       RnHasDynamicSegment,
	"singleEmptyExpr":           SingleEmptyExpr,
	"rnFormatArgs":              RnFormatArgs,
	"childRn":                   ChildRn,
	"allChildClassNames":        AllChildClassNames,
	"allListClassNames":         AllListClassNames,
	"keyAttributes":             KeyAttributes,
	"exampleEntries":            ExampleEntries,
	"hasNonIdAttrs":             HasNonIdAttrs,
	"needsPlanItem":             NeedsPlanItem,
	"hasAutoDeleteOnEmpty":      HasAutoDeleteOnEmpty,
	"hasKeepOnDestroy":          HasKeepOnDestroy,
	"hasAtomic":                 HasAtomic,
	"separateRequestClasses":    SeparateRequestClasses,
	"separateRequestAttributes": SeparateRequestAttributes,
	"hasSeparateRequest":        HasSeparateRequest,
	"recreateOnChangeClasses":   RecreateOnChangeClasses,
	"recreateChangedExpr":       RecreateChangedExpr,
	"idCount":                   IdCount,
	"mapKeyExpr":                MapKeyExpr,
	"mapKeyExample":             MapKeyExample,
	"mapKeyParse":               MapKeyParse,
	"mapKeySjsonSetStmts":       MapKeySjsonSetStmts,
	"mapKeyMatchExpr":           MapKeyMatchExpr,
	"mapKeyMatchExprVar":        MapKeyMatchExprVar,
	"mapKeyRnFormatArgs":        MapKeyRnFormatArgs,
	"mapKeyDescription":         MapKeyDescription,
	"classMinVersions":          ClassMinVersions,
	"minVersionChecks":          MinVersionChecks,
	"testCond":                  TestCond,
	"testChildClasses":          TestChildClasses,
	"deleteValue":               DeleteValue,
	"staticValueClasses":        StaticValueClasses,
}

// StaticValueClass holds the static attribute values (attributes with a value) of a child class, keyed by
// the path of class names from the root object to the class, e.g. "mribEntity/mribInst/mribDom".
type StaticValueClass struct {
	Path   string
	Values []YamlConfigAttribute
}

// StaticValueClasses recursively collects the child classes that have static attribute values.
func StaticValueClasses(children []YamlConfigChildClass) []StaticValueClass {
	return staticValueClasses(children, "")
}

func staticValueClasses(children []YamlConfigChildClass, parentPath string) []StaticValueClass {
	var classes []StaticValueClass
	for _, c := range children {
		path := c.ClassName
		if parentPath != "" {
			path = parentPath + "/" + c.ClassName
		}
		var values []YamlConfigAttribute
		for _, a := range c.Attributes {
			if a.Value != "" && !a.Id {
				values = append(values, a)
			}
		}
		if len(values) > 0 {
			classes = append(classes, StaticValueClass{Path: path, Values: values})
		}
		classes = append(classes, staticValueClasses(c.ChildClasses, path)...)
	}
	return classes
}

// AllChildClassNames recursively collects all child class names.
func AllChildClassNames(children []YamlConfigChildClass) []string {
	var names []string
	for _, c := range children {
		names = append(names, c.ClassName)
		names = append(names, AllChildClassNames(c.ChildClasses)...)
	}
	return names
}

// AllListClassNames recursively collects the unique class names of all list child classes.
func AllListClassNames(children []YamlConfigChildClass) []string {
	var names []string
	for _, c := range children {
		if c.Type == "list" && !slices.Contains(names, c.ClassName) {
			names = append(names, c.ClassName)
		}
		for _, n := range AllListClassNames(c.ChildClasses) {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	return names
}

// HasNonIdAttrs returns true if there is at least one non-id attribute (excluding value-only).
func HasNonIdAttrs(attrs []YamlConfigAttribute) bool {
	for _, a := range attrs {
		if !a.Id && a.Value == "" {
			return true
		}
	}
	return false
}

// NeedsPlanItem returns true if any child in the list needs a planItem variable
// for delete detection (list children always need it; single children need it only if a
// list-type child exists somewhere in their descendant tree).
func NeedsPlanItem(children []YamlConfigChildClass) bool {
	for _, c := range children {
		if c.Type == "list" {
			return true
		}
		if c.Type == "single" && NeedsPlanItem(c.ChildClasses) {
			return true
		}
	}
	return false
}

// HasAutoDeleteOnEmpty returns true if any child class (recursively) has auto_delete_on_empty set.
func HasAutoDeleteOnEmpty(children []YamlConfigChildClass) bool {
	for _, c := range children {
		if c.AutoDeleteOnEmpty || HasAutoDeleteOnEmpty(c.ChildClasses) {
			return true
		}
	}
	return false
}

// HasKeepOnDestroy returns true if any of the child classes, or their child classes, has keep_on_destroy set.
func HasKeepOnDestroy(children []YamlConfigChildClass) bool {
	for _, c := range children {
		if c.KeepOnDestroy || HasKeepOnDestroy(c.ChildClasses) {
			return true
		}
	}
	return false
}

// HasAtomic returns true if any of the child classes, or their child classes, has atomic set.
func HasAtomic(children []YamlConfigChildClass) bool {
	for _, c := range children {
		if c.Atomic || HasAtomic(c.ChildClasses) {
			return true
		}
	}
	return false
}

// SeparateRequestClasses recursively collects the class names of all child classes with separate_request set.
func SeparateRequestClasses(children []YamlConfigChildClass) []string {
	var names []string
	for _, c := range children {
		if c.SeparateRequest {
			names = append(names, c.ClassName)
		}
		names = append(names, SeparateRequestClasses(c.ChildClasses)...)
	}
	return names
}

// SeparateRequestAttributeClass holds the attributes of a class that have separate_request set.
type SeparateRequestAttributeClass struct {
	ClassName  string
	Attributes []YamlConfigAttribute
}

// SeparateRequestAttributes collects, for the resource class and all child classes (recursively),
// the attributes that have separate_request set. Classes without such attributes are omitted.
func SeparateRequestAttributes(config YamlConfig) []SeparateRequestAttributeClass {
	var classes []SeparateRequestAttributeClass
	add := func(className string, attrs []YamlConfigAttribute) {
		var separate []YamlConfigAttribute
		for _, a := range attrs {
			if a.SeparateRequest {
				separate = append(separate, a)
			}
		}
		if len(separate) > 0 {
			classes = append(classes, SeparateRequestAttributeClass{ClassName: className, Attributes: separate})
		}
	}
	add(config.ClassName, config.Attributes)
	var walk func(children []YamlConfigChildClass)
	walk = func(children []YamlConfigChildClass) {
		for _, c := range children {
			add(c.ClassName, c.Attributes)
			walk(c.ChildClasses)
		}
	}
	walk(config.ChildClasses)
	return classes
}

// KeyAttributeClass holds the NX-OS names of the attributes identifying the objects of a class.
type KeyAttributeClass struct {
	ClassName string
	Names     []string
}

// KeyAttributes collects, for the resource class and all child classes (recursively), the attributes identifying
// their objects. Classes without such attributes are omitted.
func KeyAttributes(config YamlConfig) []KeyAttributeClass {
	var classes []KeyAttributeClass
	add := func(className string, attrs []YamlConfigAttribute) {
		var names []string
		for _, a := range attrs {
			if a.Id {
				names = append(names, a.NxosName)
			}
		}
		if len(names) > 0 && !slices.ContainsFunc(classes, func(c KeyAttributeClass) bool { return c.ClassName == className }) {
			classes = append(classes, KeyAttributeClass{ClassName: className, Names: names})
		}
	}
	add(config.ClassName, config.Attributes)
	var walk func(children []YamlConfigChildClass)
	walk = func(children []YamlConfigChildClass) {
		for _, c := range children {
			add(c.ClassName, c.Attributes)
			walk(c.ChildClasses)
		}
	}
	walk(config.ChildClasses)
	return classes
}

// RecreateOnChangeClasses recursively collects the class names of all child classes with recreate_on_change set.
func RecreateOnChangeClasses(children []YamlConfigChildClass) []string {
	var names []string
	for _, c := range children {
		if c.RecreateOnChange {
			names = append(names, c.ClassName)
		}
		names = append(names, RecreateOnChangeClasses(c.ChildClasses)...)
	}
	return names
}

// RecreateChangedExpr returns a Go expression that is true if any attribute of a recreate_on_change class, or of its
// single child classes, differs between stateVar and configVar.
func RecreateChangedExpr(stateVar, configVar string, c YamlConfigChildClass) string {
	var conds []string
	var collect func(attributes []YamlConfigAttribute, children []YamlConfigChildClass)
	collect = func(attributes []YamlConfigAttribute, children []YamlConfigChildClass) {
		for _, a := range attributes {
			if a.Id || a.Value != "" {
				continue
			}
			conds = append(conds, fmt.Sprintf("!%s.%s.Equal(%s.%s)", stateVar, ToGoName(a.TfName), configVar, ToGoName(a.TfName)))
		}
		for _, cc := range children {
			if cc.Type == "single" {
				collect(cc.Attributes, cc.TfChildClasses)
			}
		}
	}
	collect(c.Attributes, c.TfChildClasses)
	if len(conds) == 0 {
		return "false"
	}
	return strings.Join(conds, " || ")
}

// HasSeparateRequest returns true if any child class or attribute has separate_request or recreate_on_change set.
func HasSeparateRequest(config YamlConfig) bool {
	return len(SeparateRequestClasses(config.ChildClasses)) > 0 || len(SeparateRequestAttributes(config)) > 0 || len(RecreateOnChangeClasses(config.ChildClasses)) > 0
}

// IdCount returns the number of id: true attributes.
func IdCount(attrs []YamlConfigAttribute) int {
	n := 0
	for _, a := range attrs {
		if a.Id {
			n++
		}
	}
	return n
}

// idAttrs returns only the id: true attributes in order.
func idAttrs(attrs []YamlConfigAttribute) []YamlConfigAttribute {
	var result []YamlConfigAttribute
	for _, a := range attrs {
		if a.Id {
			result = append(result, a)
		}
	}
	return result
}

// MapKeyExpr returns a Go expression to compute a map key from ID attributes
// read from a gjson result variable (e.g., "value").
func MapKeyExpr(varName string, attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return `""`
	}
	if len(ids) == 1 {
		return varName + `.Get("attributes.` + ids[0].NxosName + `").String()`
	}
	var parts []string
	for _, a := range ids {
		parts = append(parts, varName+`.Get("attributes.`+a.NxosName+`").String()`)
	}
	return strings.Join(parts, ` + ";" + `)
}

// MapKeyExample returns the map key computed from Example values of ID attributes.
// ExampleEntry is an additional list entry of the examples and acceptance tests.
type ExampleEntry struct {
	Key        string
	Attributes []ExampleEntryAttribute
}

// ExampleEntryAttribute is an attribute of an ExampleEntry.
type ExampleEntryAttribute struct {
	TfName string
	Value  string
	Hcl    string
}

// ExampleEntries returns the example_entries of a list child class with their map keys and their attributes in the order
// of the definition. The attributes can belong to the list class or to its flattened single child classes.
func ExampleEntries(c YamlConfigChildClass) []ExampleEntry {
	var attrs []YamlConfigAttribute
	var collect func(attributes []YamlConfigAttribute, children []YamlConfigChildClass)
	collect = func(attributes []YamlConfigAttribute, children []YamlConfigChildClass) {
		attrs = append(attrs, attributes...)
		for _, cc := range children {
			if cc.Type == "single" {
				collect(cc.Attributes, cc.TfChildClasses)
			}
		}
	}
	collect(c.Attributes, c.TfChildClasses)

	var entries []ExampleEntry
	for _, values := range c.ExampleEntries {
		var entry ExampleEntry
		var keys []string
		used := 0
		for _, a := range attrs {
			v, ok := values[a.TfName]
			if !ok {
				if a.Id {
					log.Fatalf("example_entries of %s: missing key attribute %s", c.ClassName, a.TfName)
				}
				continue
			}
			used++
			value := fmt.Sprint(v)
			if a.Id {
				keys = append(keys, value)
				continue
			}
			hcl := value
			if a.Type == "String" {
				hcl = strconv.Quote(value)
			}
			entry.Attributes = append(entry.Attributes, ExampleEntryAttribute{TfName: a.TfName, Value: value, Hcl: hcl})
		}
		if used != len(values) {
			log.Fatalf("example_entries of %s: unknown attributes in %v", c.ClassName, values)
		}
		entry.Key = strings.Join(keys, ";")
		entries = append(entries, entry)
	}
	return entries
}

func MapKeyExample(attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return ""
	}
	if len(ids) == 1 {
		return ids[0].Example
	}
	var parts []string
	for _, a := range ids {
		parts = append(parts, a.Example)
	}
	return strings.Join(parts, ";")
}

// MapKeyParse returns Go code to parse a map key back into individual ID values.
// For single ID: no code needed (the key IS the value).
// For composite: declares keyParts via strings.SplitN.
func MapKeyParse(keyVar string, attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) <= 1 {
		return ""
	}
	return "keyParts := strings.SplitN(" + keyVar + `, ";", ` + fmt.Sprintf("%d", len(ids)) + ")"
}

// MapKeySjsonSetStmts returns Go code with sjson.Set calls to write ID values from the parsed key.
func MapKeySjsonSetStmts(keyVar string, attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return ""
	}
	var lines []string
	if len(ids) == 1 {
		lines = append(lines, `attrs, _ = sjson.Set(attrs, "`+ids[0].NxosName+`", `+keyVar+`)`)
	} else {
		for i, a := range ids {
			lines = append(lines, fmt.Sprintf(`attrs, _ = sjson.Set(attrs, "%s", keyParts[%d])`, a.NxosName, i))
		}
	}
	return strings.Join(lines, "\n\t\t")
}

// MapKeyMatchExpr returns a Go boolean expression to check if a gjson result's
// ID attributes match the map key.
func MapKeyMatchExpr(keyVar string, className string, attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return "true"
	}
	if len(ids) == 1 {
		return `v.Get("` + className + `.attributes.` + ids[0].NxosName + `").String() == ` + keyVar
	}
	var parts []string
	for i, a := range ids {
		parts = append(parts, fmt.Sprintf(`v.Get("%s.attributes.%s").String() == keyParts[%d]`, className, a.NxosName, i))
	}
	return strings.Join(parts, " &&\n\t\t\t\t\t")
}

// MapKeyMatchExprVar is like MapKeyMatchExpr but uses a caller-supplied gjson
// result variable name instead of the hardcoded "v".
func MapKeyMatchExprVar(resultVar, keyVar, className string, attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return "true"
	}
	if len(ids) == 1 {
		return resultVar + `.Get("` + className + `.attributes.` + ids[0].NxosName + `").String() == ` + keyVar
	}
	var parts []string
	for i, a := range ids {
		parts = append(parts, fmt.Sprintf(`%s.Get("%s.attributes.%s").String() == keyParts[%d]`, resultVar, className, a.NxosName, i))
	}
	return strings.Join(parts, " &&\n\t\t\t\t\t")
}

// MapKeyRnFormatArgs returns Go expression arguments for fmt.Sprintf to build the RN from the parsed key.
func MapKeyRnFormatArgs(keyVar string, attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return ""
	}
	if len(ids) == 1 {
		if ids[0].Type == "Int64" {
			return "helpers.Must(strconv.ParseInt(" + keyVar + ", 10, 64))"
		}
		return keyVar
	}
	var args []string
	for i, a := range ids {
		part := fmt.Sprintf("keyParts[%d]", i)
		if a.Type == "Int64" {
			part = fmt.Sprintf("helpers.Must(strconv.ParseInt(keyParts[%d], 10, 64))", i)
		}
		args = append(args, part)
	}
	return strings.Join(args, ", ")
}

// MapKeyDescription returns a MarkdownDescription suffix documenting the map key.
// The output uses literal backslash-n sequences because it is embedded in a Go string literal.
func MapKeyDescription(attrs []YamlConfigAttribute) string {
	ids := idAttrs(attrs)
	if len(ids) == 0 {
		return ""
	}
	var sb strings.Builder
	if len(ids) == 1 {
		a := ids[0]
		sb.WriteString(fmt.Sprintf("\\n  - Map key: `%s` - %s", a.TfName, a.Description))
		if len(a.EnumValues) > 0 {
			quoted := make([]string, len(a.EnumValues))
			for i, v := range a.EnumValues {
				quoted[i] = fmt.Sprintf("`%s`", v)
			}
			sb.WriteString(fmt.Sprintf("\\n  - Key choices: %s", strings.Join(quoted, ", ")))
		}
		if a.MinInt != 0 || a.MaxInt != 0 {
			sb.WriteString(fmt.Sprintf("\\n  - Key range: `%v`-`%v`", a.MinInt, a.MaxInt))
		}
	} else {
		tfNames := make([]string, len(ids))
		for i, a := range ids {
			tfNames[i] = a.TfName
		}
		sb.WriteString(fmt.Sprintf("\\n  - Map key format: `<%s>`", strings.Join(tfNames, ">;<")))
		for _, a := range ids {
			sb.WriteString(fmt.Sprintf("\\n  - Key component `%s`: %s", a.TfName, a.Description))
			if len(a.EnumValues) > 0 {
				quoted := make([]string, len(a.EnumValues))
				for i, v := range a.EnumValues {
					quoted[i] = fmt.Sprintf("`%s`", v)
				}
				sb.WriteString(fmt.Sprintf(" Choices: %s.", strings.Join(quoted, ", ")))
			}
			if a.MinInt != 0 || a.MaxInt != 0 {
				sb.WriteString(fmt.Sprintf(" Range: `%v`-`%v`.", a.MinInt, a.MaxInt))
			}
		}
	}
	return sb.String()
}

// validateAtomic rejects atomic child classes that cannot be deleted on their own: atomic objects are single
// objects with a static RN, attributes of their own and no child classes, that are deleted on destroy.
func validateAtomic(children []YamlConfigChildClass) {
	for _, c := range children {
		if c.Atomic && (c.Type != "single" || c.NoDelete || c.KeepOnDestroy || len(c.ChildClasses) > 0 || RnHasDynamicSegment(c.Rn) || allAttributesHaveValue(c.Attributes)) {
			log.Fatalf("atomic class %s must be a single class with a static rn and attributes of its own, without child classes, no_delete or keep_on_destroy", c.ClassName)
		}
		validateAtomic(c.ChildClasses)
	}
}

// validateRecreateOnChange rejects recreate_on_change child classes that cannot be deleted and re-created on their
// own: single objects with a static RN, attributes of their own and no child classes, and list objects with only
// single child classes.
func validateRecreateOnChange(children []YamlConfigChildClass) {
	var onlySingles func(children []YamlConfigChildClass) bool
	onlySingles = func(children []YamlConfigChildClass) bool {
		for _, cc := range children {
			if cc.Type != "single" || cc.NoDelete || cc.KeepOnDestroy || cc.SeparateRequest || cc.RecreateOnChange || !onlySingles(cc.ChildClasses) {
				return false
			}
		}
		return true
	}
	for _, c := range children {
		if c.RecreateOnChange {
			invalid := c.NoDelete || c.KeepOnDestroy || c.Atomic || c.SeparateRequest || c.StatusReplace || c.AutoDeleteOnEmpty
			switch c.Type {
			case "single":
				invalid = invalid || len(c.ChildClasses) > 0 || RnHasDynamicSegment(c.Rn) || allAttributesHaveValue(c.Attributes)
			case "list":
				invalid = invalid || !onlySingles(c.ChildClasses)
			default:
				invalid = true
			}
			if invalid {
				log.Fatalf("recreate_on_change class %s must be a single class with a static rn and attributes of its own and without child classes, or a list class with only single child classes, without no_delete, keep_on_destroy, atomic, separate_request, status_replace or auto_delete_on_empty", c.ClassName)
			}
		}
		validateRecreateOnChange(c.ChildClasses)
	}
}

// buildTfChildClasses builds the TfChildClasses list by promoting children
// of auto-hidden classes (single-type classes where all attributes have a value).
func buildTfChildClasses(children []YamlConfigChildClass) []YamlConfigChildClass {
	var result []YamlConfigChildClass
	for _, c := range children {
		if c.Type == "single" && allAttributesHaveValue(c.Attributes) {
			// Promote this class's children up, inheriting its test settings
			promoted := buildTfChildClasses(c.ChildClasses)
			for j := range promoted {
				p := &promoted[j]
				p.ExcludeTest = p.ExcludeTest || c.ExcludeTest
				p.MinVersion = maxVersion(c.MinVersion, p.MinVersion)
				if len(c.TestTags) > 0 {
					if len(p.TestTags) > 0 {
						log.Fatalf("test_tags on both hidden class %s and its child class %s are not supported", c.ClassName, p.ClassName)
					}
					p.TestTags = c.TestTags
				}
			}
			result = append(result, promoted...)
		} else {
			flattened := c
			flattened.TfChildClasses = buildTfChildClasses(c.ChildClasses)
			result = append(result, flattened)
		}
	}
	return result
}

// buildChildTfChildClasses recursively sets TfChildClasses on all ChildClasses at every depth.
func buildChildTfChildClasses(children []YamlConfigChildClass) {
	for i := range children {
		children[i].TfChildClasses = buildTfChildClasses(children[i].ChildClasses)
		buildChildTfChildClasses(children[i].ChildClasses)
	}
}

// allAttributesHaveValue returns true if every attribute has a non-empty Value field.
func allAttributesHaveValue(attrs []YamlConfigAttribute) bool {
	for _, a := range attrs {
		if a.Value == "" {
			return false
		}
	}
	return true
}

func getTemplateSection(content, name string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	result := ""
	foundSection := false
	beginRegex := regexp.MustCompile(`\/\/template:begin\s` + name + `$`)
	endRegex := regexp.MustCompile(`\/\/template:end\s` + name + `$`)
	for scanner.Scan() {
		line := scanner.Text()
		if !foundSection {
			match := beginRegex.MatchString(line)
			if match {
				foundSection = true
				result += line + "\n"
			}
		} else {
			result += line + "\n"
			match := endRegex.MatchString(line)
			if match {
				foundSection = false
			}
		}
	}
	return result
}

func renderTemplate(templatePath, outputPath string, config interface{}) {
	file, err := os.Open(templatePath)
	if err != nil {
		log.Fatalf("Error opening template: %v", err)
	}
	defer file.Close()

	// skip first line with 'build-ignore' directive for go files
	scanner := bufio.NewScanner(file)
	if strings.HasSuffix(templatePath, ".go") {
		scanner.Scan()
	}
	var temp string
	for scanner.Scan() {
		temp = temp + scanner.Text() + "\n"
	}

	template, err := template.New(path.Base(templatePath)).Funcs(functions).Parse(temp)
	if err != nil {
		log.Fatalf("Error parsing template: %v", err)
	}

	output := new(bytes.Buffer)
	err = template.Execute(output, config)
	if err != nil {
		log.Fatalf("Error executing template: %v", err)
	}

	// create output file
	outputFile := filepath.Join(outputPath)
	existingFile, err := os.Open(outputPath)
	if err != nil {
		os.MkdirAll(filepath.Dir(outputFile), 0755)
	} else if strings.HasSuffix(templatePath, ".go") {
		existingScanner := bufio.NewScanner(existingFile)
		var newContent string
		currentSectionName := ""
		foundSections := false
		beginRegex := regexp.MustCompile(`\/\/template:begin\s(.*?)$`)
		endRegex := regexp.MustCompile(`\/\/template:end\s(.*?)$`)
		for existingScanner.Scan() {
			line := existingScanner.Text()
			if currentSectionName == "" {
				matches := beginRegex.FindStringSubmatch(line)
				if len(matches) > 1 && matches[1] != "" {
					currentSectionName = matches[1]
					foundSections = true
				} else {
					newContent += line + "\n"
				}
			} else {
				matches := endRegex.FindStringSubmatch(line)
				if len(matches) > 1 && matches[1] == currentSectionName {
					currentSectionName = ""
					newSection := getTemplateSection(string(output.Bytes()), matches[1])
					newContent += newSection
				}
			}
		}
		if foundSections && newContent != "" {
			output = bytes.NewBufferString(newContent)
		}
	}
	if existingFile != nil {
		existingFile.Close()
	}

	f, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	f.Write(output.Bytes())
}

func main() {
	resourceName := ""
	if len(os.Args) == 2 {
		resourceName = os.Args[1]
	}

	items, _ := os.ReadDir(definitionsPath)
	configs := make([]YamlConfig, len(items))
	// Iterate over definitions
	for i, filename := range items {
		yamlFile, err := os.ReadFile(filepath.Join(definitionsPath, filename.Name()))
		if err != nil {
			log.Fatalf("Error reading file: %v", err)
		}

		config := YamlConfig{}
		err = yaml.Unmarshal(yamlFile, &config)
		if err != nil {
			log.Fatalf("Error parsing yaml: %v", err)
		}
		configs[i] = config
	}

	for i := range configs {
		processMinVersions(&configs[i])
		validateAtomic(configs[i].ChildClasses)
		validateRecreateOnChange(configs[i].ChildClasses)
		configs[i].TfChildClasses = buildTfChildClasses(configs[i].ChildClasses)
		buildChildTfChildClasses(configs[i].ChildClasses)
	}

	for _, config := range configs {
		if resourceName != "" && config.Name != resourceName {
			continue
		}
		// Iterate over templates
		for _, t := range templates {
			renderTemplate(t.path, t.prefix+SnakeCase(config.Name)+t.suffix, config)
		}
	}

	renderTemplate(providerTemplate, providerLocation, configs)
	renderTemplate(objectsTemplate, objectsLocation, configs)

	changelog, err := os.ReadFile(changelogOriginal)
	if err != nil {
		log.Fatalf("Error reading changelog: %v", err)
	}
	renderTemplate(changelogTemplate, changelogLocation, string(changelog))
}

// maxVersion returns the higher of two NX-OS version strings, where "" means no minimum version.
func maxVersion(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	if nxos.MustParseVersion(a).AtLeast(nxos.MustParseVersion(b)) {
		return a
	}
	return b
}

// versionAbove returns true if version v is set and higher than scope.
func versionAbove(v, scope string) bool {
	return v != "" && (scope == "" || nxos.MustParseVersion(v).Compare(nxos.MustParseVersion(scope)) > 0)
}

// processMinVersions validates all min_version values of a definition and sets DocMinVersion on
// attributes and list child classes. DocMinVersion is only set where the effective minimum version
// (including inherited ones) is higher than the one already documented on the enclosing schema level,
// so that the requirement is documented exactly once.
func processMinVersions(config *YamlConfig) {
	for i := range config.Attributes {
		validateAttributeMinVersion(config.Name, config.Attributes[i].TfName, config.Attributes[i])
		config.Attributes[i].DocMinVersion = config.Attributes[i].MinVersion
	}
	processChildMinVersions(config.Name, config.ChildClasses, "", "")
}

// validateAttributeMinVersion validates the min_version of an attribute. Attributes with a static value
// are sent with every request, so a minimum version would reject every write to older devices.
func validateAttributeMinVersion(name, element string, a YamlConfigAttribute) {
	validateMinVersion(name, element, a.MinVersion)
	if a.MinVersion != "" && a.Value != "" {
		log.Fatalf("%s: min_version is not supported on attribute %s with a static value", name, element)
	}
}

func validateMinVersion(name, element, v string) {
	if v == "" {
		return
	}
	if _, err := nxos.ParseVersion(v); err != nil {
		log.Fatalf("%s: invalid min_version of %s: %v", name, element, err)
	}
}

// processChildMinVersions walks child classes. scope is the effective minimum version documented on the
// enclosing schema level (root or list), inherited is the effective minimum version of the parent class.
func processChildMinVersions(name string, children []YamlConfigChildClass, scope, inherited string) {
	for i := range children {
		c := &children[i]
		validateMinVersion(name, c.ClassName, c.MinVersion)
		// Single classes whose attributes all have static values are hidden and sent with every request,
		// so a minimum version would reject every write to older devices.
		if c.MinVersion != "" && c.Type == "single" && len(c.Attributes) > 0 && allAttributesHaveValue(c.Attributes) {
			log.Fatalf("%s: min_version is not supported on class %s, as all its attributes have static values", name, c.ClassName)
		}
		eff := maxVersion(inherited, c.MinVersion)
		if c.Type == "list" {
			if versionAbove(eff, scope) {
				c.DocMinVersion = eff
			}
			for j := range c.Attributes {
				a := &c.Attributes[j]
				validateAttributeMinVersion(name, c.ClassName+"."+a.NxosName, *a)
				if v := maxVersion(eff, a.MinVersion); versionAbove(v, eff) {
					a.DocMinVersion = v
				}
			}
			processChildMinVersions(name, c.ChildClasses, eff, eff)
		} else {
			for j := range c.Attributes {
				a := &c.Attributes[j]
				validateAttributeMinVersion(name, c.ClassName+"."+a.NxosName, *a)
				if v := maxVersion(eff, a.MinVersion); versionAbove(v, scope) {
					a.DocMinVersion = v
				}
			}
			processChildMinVersions(name, c.ChildClasses, scope, eff)
		}
	}
}

// ClassMinVersions returns a map of child class names to their effective minimum NX-OS version
// (including versions inherited from parent classes). Classes without a minimum version are omitted.
func ClassMinVersions(children []YamlConfigChildClass) map[string]string {
	result := map[string]string{}
	var walk func([]YamlConfigChildClass, string)
	walk = func(children []YamlConfigChildClass, inherited string) {
		for _, c := range children {
			eff := maxVersion(inherited, c.MinVersion)
			if eff != "" {
				result[c.ClassName] = maxVersion(result[c.ClassName], eff)
			}
			walk(c.ChildClasses, eff)
		}
	}
	walk(children, "")
	return result
}

// MinVersionCheck describes a class or attribute with a minimum NX-OS version, used for write-time checks.
type MinVersionCheck struct {
	// Key is the class name, or "<class name>.<attribute nxos_name>" for attributes.
	Key string
	// Version is the minimum NX-OS version.
	Version string
	// Path is the Terraform attribute path used in error messages.
	Path string
}

// MinVersionChecks returns all classes and attributes of a definition that have their own minimum NX-OS version.
func MinVersionChecks(config YamlConfig) []MinVersionCheck {
	var result []MinVersionCheck
	for _, a := range config.Attributes {
		if a.MinVersion != "" {
			result = append(result, MinVersionCheck{config.ClassName + "." + a.NxosName, a.MinVersion, a.TfName})
		}
	}
	var walk func([]YamlConfigChildClass, string)
	walk = func(children []YamlConfigChildClass, prefix string) {
		for _, c := range children {
			scope := prefix
			if c.Type == "list" {
				scope = prefix + c.TfName + "."
			}
			if c.MinVersion != "" {
				path := strings.TrimSuffix(scope, ".")
				if c.Type != "list" {
					var names []string
					for _, a := range c.Attributes {
						if a.Value == "" {
							names = append(names, a.TfName)
						}
					}
					path = prefix + strings.Join(names, "/")
					if len(names) == 0 {
						path = prefix + c.TfName
					}
				}
				result = append(result, MinVersionCheck{c.ClassName, c.MinVersion, path})
			}
			for _, a := range c.Attributes {
				if a.MinVersion != "" {
					result = append(result, MinVersionCheck{c.ClassName + "." + a.NxosName, a.MinVersion, scope + a.TfName})
				}
			}
			walk(c.ChildClasses, scope)
		}
	}
	walk(config.ChildClasses, "")
	// Merge duplicate keys (e.g. the same class at multiple paths), keeping the highest version
	var merged []MinVersionCheck
	index := map[string]int{}
	for _, c := range result {
		if i, ok := index[c.Key]; ok {
			merged[i].Version = maxVersion(merged[i].Version, c.Version)
			merged[i].Path += ", " + c.Path
			continue
		}
		index[c.Key] = len(merged)
		merged = append(merged, c)
	}
	return merged
}

// TestCond returns the Go condition under which a test attribute or child class is included in acceptance tests,
// combining test tags (any of the environment variables set) and minimum NX-OS version. Returns "" if unconditional.
func TestCond(tags []string, minVersion string) string {
	var conds []string
	if len(tags) > 0 {
		var t []string
		for _, tag := range tags {
			t = append(t, fmt.Sprintf("os.Getenv(\"%s\") != \"\"", tag))
		}
		cond := strings.Join(t, " || ")
		if len(tags) > 1 && minVersion != "" {
			cond = "(" + cond + ")"
		}
		conds = append(conds, cond)
	}
	if minVersion != "" {
		conds = append(conds, fmt.Sprintf("testAccDeviceVersionAtLeast(\"%s\")", minVersion))
	}
	return strings.Join(conds, " && ")
}
