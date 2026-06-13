package logger

import (
	"log/slog"
	"os"
)

var Log *slog.Logger

// Init initializes a high-performance structured logger.
func Init(env string) {
	var handler slog.Handler

	if env == "production" {
		// Production mode වලදී logs සියල්ල JSON format එකෙන් සකසයි (For ElasticSearch/Splunk)
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		// Development mode වලදී කියවීමට පහසු Text Format එකෙන් සකසයි
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}

	Log = slog.New(handler)
	slog.SetDefault(Log)
}