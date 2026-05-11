package mongodb

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	_defaultConnectingTimeout = 10 // max connection timeout in second
)

type MongoDb struct {
	srv                  bool
	authMechanism        string
	user                 string
	pass                 string
	tlsCert              string
	maxConnectingTimeout int

	Conn *mongo.Database
}

func New(host, db string, opts ...Option) (*MongoDb, error) {
	// Initialize new MongoDb object/struct
	obj := &MongoDb{
		maxConnectingTimeout: _defaultConnectingTimeout,
	}

	if host == "" {
		return nil, fmt.Errorf("host must not empty")
	}

	// Custom Options
	for _, opt := range opts {
		opt(obj)
	}

	// Set MongoDB Connection URI prefix
	mongoDbURI := "mongodb"
	if obj.srv == true {
		mongoDbURI = "mongodb+srv"
	}

	// Set the Auth Mechanism
	switch obj.authMechanism {
	case "x509":
		// Check if TLS Certification file exists or not
		if _, err := os.Stat(obj.tlsCert); err != nil {
			return nil, err
		}

		// Set MongoDB Connection URI
		mongoDbURI = fmt.Sprintf("%s://%s/?retryWrites=true&w=majority&authSource=$external&authMechanism=%s&tlsCertificateKeyFile=%s",
			mongoDbURI,
			host,
			"MONGODB-X509",
			obj.tlsCert,
		)
	case "password":
		// Check if input user or password is empty
		if obj.user == "" || obj.pass == "" {
			return nil, fmt.Errorf("user/password must not empty")
		}

		// Set MongoDB Connection URI
		mongoDbURI = fmt.Sprintf("%s://%s:%s@%s/?retryWrites=true&w=majority&authSource=$external",
			mongoDbURI,
			obj.user,
			obj.pass,
			host,
		)
	case "":
		return nil, fmt.Errorf("auth mechanism must not empty")
	default:
		return nil, fmt.Errorf("auth mechanism is not recognized")
	}

	// Set Server API Version to Stable Version (1)
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	clientOpts := options.Client().ApplyURI(mongoDbURI).SetServerAPIOptions(serverAPI)

	// Set context timeout for connection timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(obj.maxConnectingTimeout)*time.Second)
	defer cancel()

	// Create new connection client
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}
	// Send ping to confirm connection
	var result bson.M
	if err := client.Database(db).RunCommand(context.TODO(), bson.D{{"ping", 1}}).Decode(&result); err != nil {
		return nil, err
	}

	// Set the connection in the mongodb object/struct
	obj.Conn = client.Database(db)

	return obj, nil
}
