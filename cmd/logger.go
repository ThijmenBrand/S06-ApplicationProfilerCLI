package cmd

import (
	"fmt"

	"github.com/mattn/go-colorable"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var debug bool
var verbose bool

type PlainFormatter struct {
}

func (f *PlainFormatter) Format(entry *log.Entry) ([]byte, error) {
	return []byte(fmt.Sprintf("%s\n", entry.Message)), nil
}

func toggleDebug(cmd *cobra.Command, args []string) {
	logFormatter := &log.TextFormatter{ForceColors: true}
	log.SetFormatter(logFormatter)
	log.SetOutput(colorable.NewColorableStdout())

	if debug {
		log.Info("Debug logs enabled")
		log.SetLevel(log.DebugLevel)

		logFormatter.FullTimestamp = true
		log.SetFormatter(logFormatter)

	} else if verbose {
		log.Info("Verbose logs enabled")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(log.WarnLevel)
	}
}
