package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/wichat/wichat/backend/ms-chat/internal/config"
	searchindexservice "github.com/wichat/wichat/backend/ms-chat/internal/search-index/service"
	searchrepo "github.com/wichat/wichat/backend/ms-chat/internal/search/repository"
	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
	"github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

func main() {
	batchSize := flag.Int("batch-size", 200, "messages per Elasticsearch _bulk request")
	flag.Parse()

	cfg, err := config.Load(".env")
	if err != nil {
		log.Printf("config: %v", err)
		os.Exit(1)
	}

	appLog := logger.New(logger.Options{
		Service: "ms-chat-backfill-es",
		Env:     cfg.Env,
		Level:   cfg.LogLevel,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sqldb, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		appLog.Error("postgres open failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = sqldb.Close() }()
	sqldb.SetMaxOpenConns(4)
	sqldb.SetConnMaxLifetime(15 * time.Minute)
	if err := sqldb.PingContext(ctx); err != nil {
		appLog.Error("postgres ping failed", "err", err)
		os.Exit(1)
	}
	db := bun.NewDB(sqldb, pgdialect.New())
	defer func() { _ = db.Close() }()

	var msgKeyring *wicrypto.Keyring
	if krCfg, ok, krErr := wicrypto.LoadConfigFromEnv("WICHAT"); krErr != nil {
		appLog.Error("crypto config failed", "err", krErr)
		os.Exit(1)
	} else if ok {
		msgKeyring, err = wicrypto.NewKeyring(krCfg)
		if err != nil {
			appLog.Error("crypto keyring failed", "err", err)
			os.Exit(1)
		}
	}

	esClient, err := elasticsearch.New(cfg.ElasticsearchConfig(), appLog)
	if err != nil {
		appLog.Error("elasticsearch init failed", "err", err)
		os.Exit(1)
	}

	esRepo := searchrepo.NewEsRepository(esClient)
	pgRepo := searchrepo.NewPgRepositoryWithKeyring(db, appLog, msgKeyring)
	svc := searchindexservice.NewService(esRepo, appLog)

	total, err := svc.BackfillMessages(ctx, pgRepo, *batchSize)
	if err != nil {
		appLog.Error("backfill failed", "indexed", total, "err", err)
		os.Exit(1)
	}
	appLog.Info("backfill complete", "indexed", total)
}
