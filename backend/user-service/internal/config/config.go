package config

import (
	"os"
	"strings"
)

const (
	EnvPort                  = "PORT"
	EnvMongoURI              = "MONGO_URI"
	EnvMongoDB               = "MONGO_DB"
	EnvJWTSecret             = "JWT_SECRET"
	EnvKafkaBrokers          = "KAFKA_BROKERS"
	EnvKafkaClientID         = "KAFKA_CLIENT_ID"
	EnvKafkaGroupID          = "KAFKA_GROUP_ID"
	EnvKafkaTopicUserCreated = "KAFKA_TOPIC_USER_CREATED"
	EnvKafkaTopicUserUpdated = "KAFKA_TOPIC_USER_UPDATED"
	EnvKafkaTopicUserDeleted = "KAFKA_TOPIC_USER_DELETED"
	EnvKafkaDLQTopic         = "KAFKA_DLQ_TOPIC"
	EnvAllowedOrigins        = "ALLOWED_ORIGINS"

	DefaultPort                  = "8082"
	DefaultMongoURI              = "mongodb://localhost:27017"
	DefaultMongoDB               = "user_db"
	DefaultJWTSecret             = "your-secret-key"
	DefaultKafkaClientID         = "user-service"
	DefaultKafkaGroupID          = "user-service-group"
	DefaultKafkaTopicUserCreated = "user.created.v1"
	DefaultKafkaTopicUserUpdated = "user.updated.v1"
	DefaultKafkaTopicUserDeleted = "user.deleted.v1"
	DefaultKafkaDLQTopic         = "user.events.user-service.dlq"
	DefaultAllowedOrigins        = "http://localhost:4200,http://localhost:8085"
)

// Config holds all configuration for the user service
type Config struct {
	Port                  string
	MongoURI              string
	MongoDB               string
	JWTSecret             string
	KafkaBrokers          string
	KafkaClientID         string
	KafkaGroupID          string
	KafkaTopicUserCreated string
	KafkaTopicUserUpdated string
	KafkaTopicUserDeleted string
	KafkaDLQTopic         string
	AllowedOrigins        []string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Port:                  getEnv(EnvPort, DefaultPort),
		MongoURI:              getEnv(EnvMongoURI, DefaultMongoURI),
		MongoDB:               getEnv(EnvMongoDB, DefaultMongoDB),
		JWTSecret:             getEnv(EnvJWTSecret, DefaultJWTSecret),
		KafkaBrokers:          getEnv(EnvKafkaBrokers, ""),
		KafkaClientID:         getEnv(EnvKafkaClientID, DefaultKafkaClientID),
		KafkaGroupID:          getEnv(EnvKafkaGroupID, DefaultKafkaGroupID),
		KafkaTopicUserCreated: getEnv(EnvKafkaTopicUserCreated, DefaultKafkaTopicUserCreated),
		KafkaTopicUserUpdated: getEnv(EnvKafkaTopicUserUpdated, DefaultKafkaTopicUserUpdated),
		KafkaTopicUserDeleted: getEnv(EnvKafkaTopicUserDeleted, DefaultKafkaTopicUserDeleted),
		KafkaDLQTopic:         getEnv(EnvKafkaDLQTopic, DefaultKafkaDLQTopic),
		AllowedOrigins:        splitCSV(getEnv(EnvAllowedOrigins, DefaultAllowedOrigins)),
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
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
