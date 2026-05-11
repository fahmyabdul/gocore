package mongodb

type Option func(*MongoDb)

// Srv -.
func Srv(srv bool) Option {
	return func(c *MongoDb) {
		c.srv = srv
	}
}

// Auth -.
func Auth(authMechanism, user, pass, tlsCert string) Option {
	return func(c *MongoDb) {
		c.authMechanism = authMechanism
		c.user = user
		c.pass = pass
		c.tlsCert = tlsCert
	}
}

// MaxConnectingTimeout -.
func MaxConnectingTimeout(timeout int) Option {
	return func(c *MongoDb) {
		c.maxConnectingTimeout = timeout
	}
}
