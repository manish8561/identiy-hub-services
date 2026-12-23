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
	EnvKafkaGroupID                   = "KAFKA_GROUP_ID"
	EnvKafkaClientID                  = "KAFKA_CLIENT_ID"
	EnvKafkaTopicUserCreated          = "KAFKA_TOPIC_USER_CREATED"
	EnvKafkaTopicAccountNotifications = "KAFKA_TOPIC_ACCOUNT_NOTIFICATIONS"
	EnvKafkaDLQTopic                  = "KAFKA_DLQ_TOPIC"
	EnvSMTPHost                       = "SMTP_HOST"
	EnvSMTPPort                       = "SMTP_PORT"
	EnvSMTPUsername                   = "SMTP_USERNAME"
	EnvSMTPPassword                   = "SMTP_PASSWORD"
	EnvEmailFrom                      = "EMAIL_FROM"
	EnvAllowedOrigins                 = "ALLOWED_ORIGINS"

	DefaultPort                           = "8083"
	DefaultMongoURI                       = "mongodb://localhost:27017"
	DefaultMongoDB                        = "notification_db"
	DefaultJWTSecret                      = "your-secret-key"
	DefaultKafkaGroupID                   = "notification-service-group"
	DefaultKafkaClientID                  = "notification-service"
	DefaultKafkaTopicUserCreated          = "user.created.v1"
	DefaultKafkaTopicAccountNotifications = "account.notifications.v1"
	DefaultKafkaDLQTopic                  = "user.events.notification-service.dlq"
	DefaultSMTPPort                       = "587"
	DefaultAllowedOrigins                 = "http://localhost:4200,http://localhost:8085"
)

type Config struct {
	Port                      string
	MongoURI                  string
	MongoDB                   string
	JWTSecret                 string
	KafkaBrokers              string
	KafkaGroupID              string
	KafkaClientID             string
	TopicUserCreated          string
	TopicAccountNotifications string
	KafkaDLQTopic             string
	SMTPHost                  string
	SMTPPort                  string
	SMTPUsername              string
	SMTPPassword              string
	EmailFrom                 string
	AllowedOrigins            []string
}

func Load() Config {
	return Config{
		Port:                      env(EnvPort, DefaultPort),
		MongoURI:                  env(EnvMongoURI, DefaultMongoURI),
		MongoDB:                   env(EnvMongoDB, DefaultMongoDB),
		JWTSecret:                 env(EnvJWTSecret, DefaultJWTSecret),
		KafkaBrokers:              env(EnvKafkaBrokers, ""),
		KafkaGroupID:              env(EnvKafkaGroupID, DefaultKafkaGroupID),
		KafkaClientID:             env(EnvKafkaClientID, DefaultKafkaClientID),
		TopicUserCreated:          env(EnvKafkaTopicUserCreated, DefaultKafkaTopicUserCreated),
		TopicAccountNotifications: env(EnvKafkaTopicAccountNotifications, DefaultKafkaTopicAccountNotifications),
		KafkaDLQTopic:             env(EnvKafkaDLQTopic, DefaultKafkaDLQTopic),
		SMTPHost:                  env(EnvSMTPHost, ""),
		SMTPPort:                  env(EnvSMTPPort, DefaultSMTPPort),
		SMTPUsername:              env(EnvSMTPUsername, ""),
		SMTPPassword:              env(EnvSMTPPassword, ""),
		EmailFrom:                 env(EnvEmailFrom, ""),
		AllowedOrigins:            splitCSV(env(EnvAllowedOrigins, DefaultAllowedOrigins)),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}
