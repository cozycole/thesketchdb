package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/go-playground/form/v4"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cozycole/thesketchdb/internal/fileStore"
	"github.com/cozycole/thesketchdb/internal/mail"
	"github.com/cozycole/thesketchdb/internal/vite"
	"github.com/cozycole/thesketchdb/internal/web"
	"github.com/cozycole/thesketchdb/ui"
)

func newDependencies(
	config web.AppConfig,
) (web.AppDependencies, func(), error) {
	dev := config.DevEnv

	dbpool, err := openDB(env("DB_URL", dev))
	if err != nil {
		return web.AppDependencies{}, nil, err
	}

	cleanup := func() {
		dbpool.Close()
	}

	success := false
	defer func() {
		if !success {
			cleanup()
		}
	}()

	client := S3Client(
		env("S3_ENDPOINT", dev),
		env("S3_KEY", dev),
		env("S3_SECRET", dev),
	)
	fileStorage := &fileStore.S3Storage{
		Client:     client,
		BucketName: env("S3_BUCKET", dev),
	}

	archiveClient := S3Client(
		env("S3_ARCHIVE_ENDPOINT", dev),
		env("S3_ARCHIVE_KEY", dev),
		env("S3_ARCHIVE_SECRET", dev),
	)
	archiveStorage := &fileStore.S3Storage{
		Client:     archiveClient,
		BucketName: env("S3_ARCHIVE_BUCKET", dev),
	}

	mailApiKey := os.Getenv("MAIL_API_KEY")
	mailDomain := os.Getenv("MAIL_DOMAIN")
	mailSender := os.Getenv("MAIL_SENDER")
	if mailApiKey == "" || mailDomain == "" || mailSender == "" {
		return web.AppDependencies{}, nil, errors.New("error: mailer config")
	}

	mailer := mail.New(mailDomain, mailApiKey, mailSender)

	sessionManager := scs.New()
	sessionManager.Store = pgxstore.New(dbpool)
	sessionManager.Lifetime = 90 * 24 * time.Hour
	sessionManager.Cookie.Secure = true

	viteAssets, err := vite.New(
		config.DevEnv,
		config.ManifestPath,
	)
	if err != nil {
		return web.AppDependencies{}, nil, err
	}

	var templateFS fs.FS = ui.Files
	if config.DevEnv {
		templateFS = os.DirFS("./ui")
	}

	templateFuncs := web.TemplateFunctions
	templateFuncs["viteEntry"] = viteAssets.Entry
	templateFuncs["viteClient"] = viteAssets.Client

	templateCache, err := web.NewTemplateCache(templateFS, templateFuncs)
	if err != nil {
		return web.AppDependencies{}, nil, err
	}

	formDecoder := form.NewDecoder()

	success = true
	return web.AppDependencies{
		DB:             dbpool,
		FileStorage:    fileStorage,
		ArchiveStorage: archiveStorage,
		Mailer:         mailer,
		TemplateFS:     templateFS,
		TemplateFuncs:  templateFuncs,
		TemplateCache:  templateCache,
		FormDecoder:    formDecoder,
		SessionManager: sessionManager,
		InfoLog:        log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime),
		ErrorLog:       log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile),
	}, cleanup, nil
}

func openDB(dsn string) (*pgxpool.Pool, error) {
	dbpool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	if err = dbpool.Ping(context.Background()); err != nil {
		return nil, err
	}
	return dbpool, nil
}

func S3Client(endpoint, key, secret string) *s3.S3 {
	s3Config := &aws.Config{
		Credentials:      credentials.NewStaticCredentials(key, secret, ""),
		Endpoint:         aws.String(endpoint),
		Region:           aws.String("us-east-1"),
		S3ForcePathStyle: aws.Bool(false),
	}

	newSession := session.Must(session.NewSession(s3Config))
	return s3.New(newSession)
}

func env(key string, dev bool) string {
	if dev {
		return os.Getenv("DEV_" + key)
	}
	return os.Getenv(key)
}
