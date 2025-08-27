package config

import (
	"context"
	"fmt"
	"scalper/repositories"

	"github.com/qiniu/qmgo"
	qmgoOpts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type MongoDBConfig struct {
	URI      string
	Database string
}

func InitMongo(cfg MongoDBConfig, ctx context.Context, logger *zap.Logger) (*qmgo.Client, *repositories.Factory, error) {
	cmdMonitor := &event.CommandMonitor{
		Started: func(_ context.Context, evt *event.CommandStartedEvent) {
			fmt.Printf("[MONGO START] %s %v\n", evt.CommandName, evt.Command)
		},
		Succeeded: func(_ context.Context, evt *event.CommandSucceededEvent) {
			fmt.Printf("[MONGO SUCCESS] %s (%.2fms)\n", evt.CommandName, float64(evt.DurationNanos)/1e6)
		},
		Failed: func(_ context.Context, evt *event.CommandFailedEvent) {
			fmt.Printf("[MONGO FAIL] %s: %v\n", evt.CommandName, evt.Failure)
		},
	}

	cliOpts := options.Client().
		ApplyURI("mongodb://localhost:27017").
		SetMonitor(cmdMonitor)

	qmgoClientOpts := qmgoOpts.ClientOptions{
		ClientOptions: cliOpts,
	}

	client, err := qmgo.NewClient(ctx, &qmgo.Config{Uri: cfg.URI}, qmgoClientOpts)

	if err != nil {
		return nil, nil, err
	}

	db := client.Database(cfg.Database)

	repos := repositories.NewFactory(ctx, db, logger)

	return client, repos, nil
}

func Close(client *qmgo.Client, ctx context.Context, logger *zap.Logger) {
	if client != nil {
		if err := client.Close(ctx); err != nil {
			logger.Error("close mongo failed", zap.Error(err))
		}
	}
}
