package internal

import (
	"log"
	"os"
	"url_shortener/internal/storage"
)

type ConfigService struct {
	dbConnectionUrl string
	user            string
	password        string
	databaseName    string
	dbPort          string
	host            string
	appPort         string
	storageType     storage.TypeOfStorage
}

func (c *ConfigService) GetDbConnectionUrl() string            { return c.dbConnectionUrl }
func (c *ConfigService) GetUser() string                       { return c.user }
func (c *ConfigService) GetPassword() string                   { return c.password }
func (c *ConfigService) GetDatabaseName() string               { return c.databaseName }
func (c *ConfigService) GetDbPort() string                     { return c.dbPort }
func (c *ConfigService) GetAppPort() string                    { return c.appPort }
func (c *ConfigService) GetHost() string                       { return c.host }
func (c *ConfigService) GetStorageType() storage.TypeOfStorage { return c.storageType }

func NewConfigService() *ConfigService {
	var storageT storage.TypeOfStorage

	user, ok := os.LookupEnv("DB_USER")
	if !ok {
		log.Fatal("USER var not set")
	}

	password, ok := os.LookupEnv("PASSWORD")
	if !ok {
		log.Fatal("PASSWORD var not set")
	}

	databaseName, ok := os.LookupEnv("DATABASE_NAME")
	if !ok {
		log.Fatal("DATABASE_NAME var not set")
	}

	dbPort, ok := os.LookupEnv("DB_PORT")
	if !ok {
		log.Fatal("DB_PORT var not set")
	}

	host, ok := os.LookupEnv("HOST")
	if !ok {
		log.Fatal("HOST var not set")
	}

	appPort, ok := os.LookupEnv("APP_PORT")
	if !ok {
		log.Fatal("APP_PORT var not set")
	}

	storageType, ok := os.LookupEnv("STORAGE_TYPE")
	if !ok {
		log.Fatal("STORAGE_TYPE var not set")
	}

	if storageType == "postgres" {
		storageT = storage.Postgres
	} else if storageType == "inmemory" {
		storageT = storage.InMemory
	}

	return &ConfigService{
		dbConnectionUrl: "postgresql://" + user + ":" + password + "@" + host + ":" + dbPort + "/" + databaseName,
		user:            user,
		password:        password,
		databaseName:    databaseName,
		dbPort:          dbPort,
		appPort:         appPort,
		host:            host,
		storageType:     storageT,
	}
}
