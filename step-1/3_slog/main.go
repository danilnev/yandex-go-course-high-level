package main

import (
	"log/slog"
	"os"
)

func LogUserAction(logger *slog.Logger, user string, action string) {

	logger.Info("info", slog.String("user", user), slog.String("action", action))

}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdin, nil))

	LogUserAction(logger, "Danil", "finished")
}
