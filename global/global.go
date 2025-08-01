package global

import (
	"database/sql"
	"go-ddd-project-structure/pkg/logger"
	"go-ddd-project-structure/pkg/setting"

	"github.com/redis/go-redis/v9"
	// "github.com/segmentio/kafka-go"
)

var (
	Config        setting.Config
	Logger        *logger.LoggerZap
	Mdbc          *sql.DB
	Rdb           *redis.Client
	// KafkaProducer *kafka.Writer
)
