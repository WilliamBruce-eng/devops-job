package main

import "github.com/codegangsta/cli"

var serverFlags = []cli.Flag{
	// Common flags.
	cli.StringFlag{
		EnvVar: "CMS_URL",
		Name:   "cms-url",
		Usage:  "the url of the service.",
		Value:  "http://127.0.0.1:8886",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_NAME",
		Name:   "name",
		Usage:  "the name of the service, exposed for service discovery.",
		Value:  "Job",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_URL",
		Name:   "url",
		Usage:  "the url of the service.",
		Value:  "http://127.0.0.1:8890",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_ADDR",
		Name:   "addr",
		Usage:  "the address of the service (with the port).",
		Value:  ":8890",
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_PORT",
		Name:   "port",
		Usage:  "the port of the service.",
		Value:  8890,
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_USAGE",
		Name:   "usage",
		Usage:  "the usage of the service, exposed for service discovery.",
		Value:  "Operations about the users.",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_JWT_SECRET",
		Name:   "jwt-secret",
		Usage:  "the secert used to encode the json web token.",
		Value:  "4Rtg8BPKwixXy2ktDPxoMMAhRzmo9mmuZjvKONGPZZQSaJWNLijxR42qRgq0iBb5",
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_MAX_PING_COUNT",
		Name:   "max-ping-count",
		Usage:  "the amount to ping the server before we give up.",
		Value:  3,
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_LOG_LEVEL",
		Name:   "log-level",
		Usage:  "the log level mode.",
		Value:  "DEBUG",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_LANGUAGE",
		Name:   "language",
		Usage:  "the default language.",
		Value:  "zh-CN",
	},
	cli.Float64Flag{
		EnvVar: "MICROSERVICE_RATE_LIMIT",
		Name:   "rate-limit",
		Usage:  "the default rate limit.",
		Value:  0.01,
	},

	// TLS flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_TLS_CRT",
		Name:   "tls-crt",
		Usage:  "the tls crt.",
		Value:  "./certificate/server.crt",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_TLS_KEY",
		Name:   "tls-key",
		Usage:  "the tls key.",
		Value:  "./certificate/server.key",
	},

	// Database flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_DRIVER",
		Name:   "database-driver",
		Usage:  "the driver of the database.",
		Value:  "postgres",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_NAME",
		Name:   "database-name",
		Usage:  "the name of the database.",
		Value:  "job",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_HOST",
		Name:   "database-host",
		Usage:  "the host of the database.",
		Value:  "127.0.0.1",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_PORT",
		Name:   "database-port",
		Usage:  "the port of the database.",
		Value:  "5432",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_USER",
		Name:   "database-user",
		Usage:  "the user of the database.",
		Value:  "job",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_PASSWORD",
		Name:   "database-password",
		Usage:  "the password of the database.",
		Value:  "cLaj8dEq9cyB",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_CHARSET",
		Name:   "database-charset",
		Usage:  "the charset of the database.",
		Value:  "utf8",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_LOC",
		Name:   "database-loc",
		Usage:  "the timezone of the database.",
		Value:  "Local",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_SSLMODE",
		Name:   "database-sslmode",
		Usage:  "the sslmode of the database.",
		Value:  "disable",
	},
	cli.BoolFlag{
		EnvVar: "MICROSERVICE_DATABASE_PARSE_TIME",
		Name:   "database-parse_time",
		Usage:  "parse the time.",
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_PAGINATION_PAGE",
		Name:   "pagination_page",
		Usage:  "the default page of api query from database.",
		Value:  1,
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_PAGINATION_SIZE",
		Name:   "pagination_size",
		Usage:  "the default page size of api query from database.",
		Value:  10,
	},

	// Prometheus flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_PROMETHEUS_NAMESPACE",
		Name:   "prometheus-namespace",
		Usage:  "the prometheus namespace.",
		Value:  "service",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_PROMETHEUS_SUBSYSTEM",
		Name:   "prometheus-subsystem",
		Usage:  "the subsystem of the promethues.",
		Value:  "user",
	},

	// Consul flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_CONSUL_CHECK_INTERVAL",
		Name:   "consul-check_interval",
		Usage:  "the interval of consul health check.",
		Value:  "30s",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_CONSUL_CHECK_TIMEOUT",
		Name:   "consul-check_timeout",
		Usage:  "the timeout of consul health check.",
		Value:  "1s",
	},
	cli.StringSliceFlag{
		EnvVar: "MICROSERVICE_CONSUL_TAGS",
		Name:   "consul-tags",
		Usage:  "the service tags for consul.",
		Value: &cli.StringSlice{
			"user",
			"micro",
		},
	},
}
