package cmd

import (
	"github.com/mattn/go-colorable"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

// represents the -d and -v flags
// use log.GetLevel() to access these from other modules or files
var debug bool
var verbose bool

// type PlainFormatter struct {
// }

// func (f *PlainFormatter) Format(entry *log.Entry) ([]byte, error) {
// 	return []byte(fmt.Sprintf("%s\n", entry.Message)), nil
// }

func toggleDebug(cmd *cobra.Command, args []string) {
	// make logger use ANSI Colors
	logFormatter := &log.TextFormatter{ForceColors: true}
	log.SetFormatter(logFormatter)
	log.SetOutput(colorable.NewColorableStdout())

	if debug { // Debug flag set, automatically enable verbose as well.
		log.Info("Debug logs enabled")
		log.SetLevel(log.DebugLevel)

		logFormatter.FullTimestamp = true
		log.SetFormatter(logFormatter)

	} else if verbose { // Verbose flag set
		log.Info("Verbose logs enabled")
		log.SetLevel(log.InfoLevel)
	} else { // Normal
		log.SetLevel(log.WarnLevel)
	}
}
