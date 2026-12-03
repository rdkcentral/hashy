// SPDX-FileCopyrightText: 2026 Comcast Cable Communications Management, LLC
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"github.com/rdkcentral/sallust"
	"github.com/spf13/viper"
	"go.uber.org/fx"
)

// Provide requires a *viper.Viper and produces all the configuration
// objects in this package.
func Provide() fx.Option {
	return fx.Options(
		fx.Provide(
			func(v *viper.Viper) (cfg Main, err error) {
				err = v.UnmarshalExact(&cfg)
				return
			},
			func(m Main) DNS {
				return m.DNS
			},
			func(m Main) Groups {
				return m.Groups
			},
			func(m Main) sallust.Config {
				return m.Logging
			},
			func(d DNS) Zone {
				return d.Zone
			},
			func(d DNS) UDPServers {
				return d.UDP
			},
			func(d DNS) TCPServers {
				return d.TCP
			},
		),
	)
}
