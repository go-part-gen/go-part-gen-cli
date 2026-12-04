package main

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"os"
	"time"

	"github.com/urfave/cli/v3"
)

func main() {
	//PrintVersion(nil)
	cli.VersionPrinter = PrintVersion
	cmd := &cli.Command{
		Commands: []*cli.Command{
			{
				Name:      "generate",
				Usage:     "Generate NVS partition",
				Action:    ProcessCommandGenerate,
				UsageText: "go-part-gen generate [-h] [--version {1,2}] [--outdir OUTDIR] input output size",
				Flags: []cli.Flag{
					&cli.IntFlag{
						Name:  FlagVersionLabel,
						Value: 2,
						Usage: `Set multipage blob version
Version 1 - Multipage blob support disabled
Version 2 - Multipage blob support enabled`,
					},
					&cli.StringFlag{
						Name:  FlagOutDirLabel,
						Value: "",
						Usage: `Output directory to store file created`,
					},
				},
				Arguments: []cli.Argument{
					&cli.StringArg{
						Name:      ArgInputLabel,
						UsageText: "Path to CSV file to parse",
					},
					&cli.StringArg{
						Name:      ArgOutputLabel,
						UsageText: "Path to output NVS binary file",
					},
					&cli.IntArg{
						Name:      ArgSizeLabel,
						UsageText: "Size of NVS partition in bytes (must be multiple of 4096)",
					},
				},
			},
			{
				Name:      "generate-key",
				Usage:     "Generate keys for encryption",
				Action:    ProcessCommandGenerateKey,
				UsageText: "go-part-gen generate-key [-h] [--keyfile KEYFILE] [--outdir OUTDIR]",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  FlagKeyfileLabel,
						Value: fmt.Sprintf("keys-%s.bin", time.Now().Format("2006-01-02_15-04-05")),
						Usage: `Path to output encryption keys file`,
					},
					&cli.StringFlag{
						Name:  FlagOutDirLabel,
						Value: "",
						Usage: `Output directory to store file created`,
					},
					&cli.BoolFlag{
						Name:  FlagKeyProtectHMAC,
						Usage: "If set, the NVS encryption key protection scheme based on HMAC peripheral is used; else the default scheme based on Flash Encryption is used",
					},
					&cli.BoolFlag{
						Name:  FlagKpHmacKeygen,
						Usage: "Generate the HMAC key for HMAC-based encryption scheme",
					},
					&cli.StringFlag{
						Name:  FlagKpHmacKeyfile,
						Usage: "Path to output HMAC key file",
						Value: "hmac.bin",
					},
					&cli.StringFlag{
						Name:  FlagKpHmacInputkey,
						Usage: "File having the HMAC key for generating the NVS encryption keys",
					},
				},
			},
			{
				Name:      "encrypt",
				Usage:     "Generate NVS encrypted partition",
				Action:    ProcessCommandEncrypt,
				UsageText: "go-part-gen encrypt [-h] [--version {1,2}] [--keygen] [--keyfile KEYFILE] [--inputkey INPUTKEY] [--outdir OUTDIR] input output size",
				Flags: []cli.Flag{
					&cli.IntFlag{
						Name:  FlagVersionLabel,
						Value: 2,
						Usage: `Set multipage blob version
Version 1 - Multipage blob support disabled
Version 2 - Multipage blob support enabled`,
					},
					&cli.BoolFlag{
						Name:  FlagKeygenLabel,
						Usage: `Generates key for encrypting NVS partition`,
					},
					&cli.StringFlag{
						Name:  FlagKeyfileLabel,
						Value: "",
						Usage: `Path to output encryption keys file`,
					},
					&cli.StringFlag{
						Name:  FlagInputKeyLabel,
						Value: "",
						Usage: `File having key for encrypting NVS partition`,
					},
					&cli.StringFlag{
						Name:  FlagOutDirLabel,
						Value: "",
						Usage: `Output directory to store file created`,
					},
					&cli.BoolFlag{
						Name:  FlagKeyProtectHMAC,
						Usage: "If set, the NVS encryption key protection scheme based on HMAC peripheral is used; else the default scheme based on Flash Encryption is used",
					},
					&cli.BoolFlag{
						Name:  FlagKpHmacKeygen,
						Usage: "Generate the HMAC key for HMAC-based encryption scheme",
					},
					&cli.StringFlag{
						Name:  FlagKpHmacKeyfile,
						Usage: "Path to output HMAC key file",
						Value: "hmac.bin",
					},
					&cli.StringFlag{
						Name:  FlagKpHmacInputkey,
						Usage: "File having the HMAC key for generating the NVS encryption keys",
					},
				},
				Arguments: []cli.Argument{
					&cli.StringArg{
						Name:      ArgInputLabel,
						UsageText: "Path to CSV file to parse",
					},
					&cli.StringArg{
						Name:      ArgOutputLabel,
						UsageText: "Path to output NVS binary file",
					},
					&cli.IntArg{
						Name:      ArgSizeLabel,
						UsageText: "Size of NVS partition in bytes (must be multiple of 4096)",
					},
				},
			},
			{
				Name:      "decrypt",
				Usage:     "Decrypt NVS encrypted partition",
				Action:    ProcessCommandDecrypt,
				UsageText: "go-part-gen decrypt [-h] [--outdir OUTDIR] input key output",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  FlagOutDirLabel,
						Value: "",
						Usage: `Output directory to store file created`,
					},
				},
				Arguments: []cli.Argument{
					&cli.StringArg{
						Name:      ArgInputLabel,
						UsageText: "Path to encrypted NVS partition file to parse",
					},
					&cli.StringArg{
						Name:      ArgKeyLabel,
						UsageText: "Path to file having keys for decryption",
					},
					&cli.StringArg{
						Name:      ArgOutputLabel,
						UsageText: "Path to output decrypted binary file",
					},
				},
			},
		},
		Name:    "go-part-gen",
		Usage:   "A utility to creates NVS binary file from key-value pairs of CSV file.",
		Version: version,
		Action:  func(ctx context.Context, c *cli.Command) error { return nil },
		MutuallyExclusiveFlags: []cli.MutuallyExclusiveFlags{
			{
				Required: false,
				Flags: [][]cli.Flag{
					{
						&cli.BoolFlag{
							Name:  GlobalFlagLogDebug,
							Usage: "Activate the DEBUG log output and higher.",
							Action: func(ctx context.Context, cmd *cli.Command, v bool) error {
								slog.SetLogLoggerLevel(slog.LevelDebug)
								return nil
							},
						},
					},
					{
						&cli.BoolFlag{
							Name:  GlobalFlagLogInfo,
							Usage: "Activate the INFO log output and higher.",
							Action: func(ctx context.Context, cmd *cli.Command, v bool) error {
								slog.SetLogLoggerLevel(slog.LevelInfo)
								return nil
							},
						},
					},
					{
						&cli.BoolFlag{
							Name:  GlobalFlagLogWarn,
							Usage: "Activate the WARN log output and higher.",
							Action: func(ctx context.Context, cmd *cli.Command, v bool) error {
								slog.SetLogLoggerLevel(slog.LevelWarn)
								return nil
							},
						},
					},
					{
						&cli.BoolFlag{
							Name:  GlobalFlagLogError,
							Usage: "Activate the ERROR log output and higher.",
							Action: func(ctx context.Context, cmd *cli.Command, v bool) error {
								slog.SetLogLoggerLevel(slog.LevelError)
								return nil
							},
						},
					},
					{
						&cli.BoolFlag{
							Name:  GlobalFlagLogSilent,
							Usage: "Deactivate all log output.",
							Action: func(ctx context.Context, cmd *cli.Command, v bool) error {
								slog.SetLogLoggerLevel(math.MaxInt32)
								return nil
							},
						},
					},
				},
			},
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.Error("Error running the app", "error", err)
	}
}
