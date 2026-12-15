resource "nxos_hardware_telemetry" "example" {
  sflow_admin_state                = "enabled"
  sflow_agent_address              = "172.24.141.69"
  sflow_counter_poll_interval      = 30
  sflow_control                    = "stateful-ha"
  sflow_max_header_size            = 64
  sflow_packet_sampling_rate       = 4096
  sflow_receiver_max_datagram_size = 1400
  sflow_receiver_port              = 2055
  receivers = {
    "management;10.92.198.113" = {
      source_address = "10.0.0.1"
    }
  }
  data_sources = {
    "eth1/10" = {}
  }
  netflow_rtp_ipv4     = true
  netflow_rtp_ipv6     = true
  netflow_rtp_history  = 2000
  netflow_rtp_ipv4_acl = "RTP_ACL_V4"
  netflow_rtp_ipv6_acl = "RTP_ACL_V6"
  netflow_rtp_timeout  = 10
  netflow_instances = {
    "netflow" = {
      admin_state           = "enabled"
      collect_tunnel_header = true
      control               = "stateful-ha"
      timeout               = 60
      records = {
        "RECORD1" = {
          collect     = "count-bytes"
          description = "ipv4flow"
          match       = "src-ipv4"
        }
      }
      exporters = {
        "EXPORTER1" = {
          description             = "exportversion9"
          dscp                    = 46
          destination_address     = "10.1.1.1"
          destination_port        = 5641
          interface_table_timeout = 600
          source_address          = "10.1.1.2"
          source_interface        = "lo0"
          exporter_stats_timeout  = 600
          template_data_timeout   = 300
          version                 = "v9"
          vrf_name                = "management"
        }
      }
      monitors = {
        "MONITOR1" = {
          description      = "IPv4Monitor"
          record_target_dn = "sys/hwtelemetry/netflow/inst-netflow/recordp-[RECORD1]"
          collector_buckets = {
            "1" = {
              description = "My bucket"
              hash_high   = 4294967295
              hash_low    = 0
              exporters = {
                "sys/hwtelemetry/netflow/inst-netflow/collector-[EXPORTER1]" = {}
              }
            }
          }
        }
      }
      profiles = {
        "PROFILE1" = {
          burst_interval_shift                 = 10
          collect_interval                     = 200
          description                          = "My profile"
          ip_packet_id_shift                   = 10
          mtu                                  = 9000
          sequence_number_guess_threshold_high = 100
          sequence_number_guess_threshold_low  = 50
          source_port                          = 10000
          payload_length_bins = {
            "1" = {
              description = "My payload bin"
              high        = 200
              low         = 100
            }
          }
          receive_window_size_bins = {
            "1" = {
              description = "My window bin"
              high        = 2000
              low         = 1000
            }
          }
          tcp_option_header_length_bins = {
            "1" = {
              description = "My TCP option bin"
              high        = 10
              low         = 5
            }
          }
        }
      }
      forward_instance_targets = {
        "436207616" = {
          collector_id = 1
          direction    = "in"
          filter_type  = "ipv4"
          monitors = {
            "sys/hwtelemetry/netflow/inst-netflow/monitor-[MONITOR1]" = {
              flow_direction = "in"
              protocol       = "ipv4"
            }
          }
          profile_target_dn = "sys/hwtelemetry/netflow/inst-netflow/prof-[PROFILE1]"
        }
      }
    }
  }
}
