package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	gopartgen "github.com/go-part-gen/go-partition-generator"
	"github.com/urfave/cli/v3"
)

func ProcessCommandGenerateKey(ctx context.Context, c *cli.Command) error {
	// go-part-gen generate-key [-h] [--keyfile KEYFILE] [--outdir OUTDIR]

	outputKeyFileName := c.String(FlagKeyfileLabel)
	outputPath := c.String(FlagOutDirLabel)

	inputHmacKeyFile := c.String(FlagKpHmacInputkey)
	outputHmacFileName := c.String(FlagKpHmacKeyfile)
	protectHmac := c.Bool(FlagKeyProtectHMAC)

	keyConfig := gopartgen.NvsKeyConfig{
		ProtectHmac:  protectHmac,
		GenerateHmac: c.Bool(FlagKpHmacKeygen),
	}

	if protectHmac && !keyConfig.GenerateHmac {
		if len(inputHmacKeyFile) == 0 {
			return fmt.Errorf("hmac Key input file (HMAC-based encryption scheme) missing!")
		}
		slog.Debug("reading HMAC from file", "inputHmacKeyFile", inputHmacKeyFile)
		buffer, err := os.ReadFile(inputHmacKeyFile)
		if err != nil {
			return err
		}
		keyConfig.HmacKey = buffer[:gopartgen.KeyLength]
	}

	buffer, hmac, err := gopartgen.GenerateKey(keyConfig)
	if err != nil {
		slog.Error("Error while generating keys", "error", err)
		return err
	}
	if keyConfig.GenerateHmac {
		outputKeyfilePath := filepath.Join(outputPath, outputHmacFileName)
		slog.Debug("writing HMAC to file", "outputKeyfilePath", outputKeyfilePath)
		err := os.WriteFile(outputKeyfilePath, hmac, 0644)
		if err != nil {
			slog.Error("Error while writing HMAC key", "error", err)
			return err
		}
	}

	outputFilePath := filepath.Join(outputPath, outputKeyFileName)
	slog.Debug("writing keys to file", "outputFilePath", outputFilePath)
	outputFile, err := os.OpenFile(outputFilePath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		slog.Error("Error while opening output file", "outputFile", outputFile, "error", err)
		return err
	}
	defer outputFile.Close()

	outputFile.Write(buffer)
	return nil
}
