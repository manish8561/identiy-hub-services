package config

import (
	"os"
	"strings"
)

const (
	EnvPort                           = "PORT"
	EnvMongoURI                       = "MONGO_URI"
	EnvMongoDB                        = "MONGO_DB"
	EnvJWTSecret                      = "JWT_SECRET"
	EnvKafkaBrokers                   = "KAFKA_BROKERS"
	EnvKafkaClientID                  = "KAFKA_CLIENT_ID"
	EnvKafkaTopicUserCreated          = "KAFKA_TOPIC_USER_CREATED"
	EnvKafkaTopicUserUpdated          = "KAFKA_TOPIC_USER_UPDATED"
	EnvKafkaTopicUserDeleted          = "KAFKA_TOPIC_USER_DELETED"
	EnvKafkaTopicAccountNotifications = "KAFKA_TOPIC_ACCOUNT_NOTIFICATIONS"
	EnvCookieSecure                   = "COOKIE_SECURE"
	EnvCookieMaxAge                   = "COOKIE_MAX_AGE"
	EnvCookieSameSite                 = "COOKIE_SAME_SITE"
	EnvCookieDomain                   = "COOKIE_DOMAIN"
	EnvFrontendURL                    = "FRONTEND_URL"
	EnvAllowedOrigins                 = "ALLOWED_ORIGINS"

	DefaultPort                           = "8081"
	DefaultMongoURI                       = "mongodb://localhost:27017"
	DefaultMongoDB                        = "auth_db"
	DefaultJWTSecret                      = "your-secret-key"
	DefaultKafkaClientID                  = "auth-service"
	DefaultKafkaTopicUserCreated          = "user.created.v1"
	DefaultKafkaTopicUserUpdated          = "user.updated.v1"
	DefaultKafkaTopicUserDeleted          = "user.deleted.v1"
	DefaultKafkaTopicAccountNotifications = "account.notifications.v1"
	DefaultCookieMaxAge                   = 24 * 60 * 60
	DefaultCookieSameSite                 = "Lax"
	DefaultFrontendURL                    = "http://localhost:4200"
	DefaultAllowedOrigins                 = "http://localhost:4200,http://localhost:8085"
)

// Config holds all configuration for the auth service
type Config struct {
	Port                           string
	MongoURI                       string
	MongoDB                        string
	JWTSecret                      string
	KafkaBrokers                   string
	KafkaClientID                  string
	KafkaTopicUserCreated          string
	KafkaTopicUserUpdated          string
	KafkaTopicUserDeleted          string
	KafkaTopicAccountNotifications string
	CookieSecure                   bool
	CookieMaxAge                   int
	CookieSameSite                 string
	CookieDomain                   string
	FrontendURL                    string
	AllowedOrigins                 []string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Port:                           getEnv(EnvPort, DefaultPort),
		MongoURI:                       getEnv(EnvMongoURI, DefaultMongoURI),
		MongoDB:                        getEnv(EnvMongoDB, DefaultMongoDB),
		JWTSecret:                      getEnv(EnvJWTSecret, DefaultJWTSecret),
		KafkaBrokers:                   getEnv(EnvKafkaBrokers, ""),
		KafkaClientID:                  getEnv(EnvKafkaClientID, DefaultKafkaClientID),
		KafkaTopicUserCreated:          getEnv(EnvKafkaTopicUserCreated, DefaultKafkaTopicUserCreated),
		KafkaTopicUserUpdated:          getEnv(EnvKafkaTopicUserUpdated, DefaultKafkaTopicUserUpdated),
		KafkaTopicUserDeleted:          getEnv(EnvKafkaTopicUserDeleted, DefaultKafkaTopicUserDeleted),
		KafkaTopicAccountNotifications: getEnv(EnvKafkaTopicAccountNotifications, DefaultKafkaTopicAccountNotifications),
		CookieSecure:                   parseBoolEnv(os.Getenv(EnvCookieSecure), false),
		CookieMaxAge:                   parseIntEnv(os.Getenv(EnvCookieMaxAge), DefaultCookieMaxAge),
		CookieSameSite:                 getEnv(EnvCookieSameSite, DefaultCookieSameSite),
		CookieDomain:                   getEnv(EnvCookieDomain, ""),
		FrontendURL:                    strings.TrimRight(getEnv(EnvFrontendURL, DefaultFrontendURL), "/"),
		AllowedOrigins:                 splitCSV(getEnv(EnvAllowedOrigins, DefaultAllowedOrigins)),
	}
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
