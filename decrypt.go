package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"

	gopartgen "github.com/go-part-gen/go-partition-generator"
	"github.com/urfave/cli/v3"
)

func ProcessCommandDecrypt(ctx context.Context, c *cli.Command) error {

	inputFilename := c.StringArg(ArgInputLabel)
	inputKeyFile := c.StringArg(ArgKeyLabel)
	outputFilename := c.StringArg(ArgOutputLabel)
	outputDir := c.String(FlagOutDirLabel)

	ext := filepath.Ext(inputFilename)
	if ext != ".bin" {
		slog.Error("Only `.bin` extension allowed in input", "input", inputFilename)
		return nil
	}

	fileBuffer, err := os.ReadFile(inputFilename)
	if err != nil {
		slog.Error("Error while reading input file", "input", inputFilename)
		return err
	}

	keyBuffer, err := os.ReadFile(inputKeyFile)
	if err != nil {
		slog.Error("Error while reading key file", "key", inputKeyFile)
		return err
	}

	decryptConfig := gopartgen.NvsDecryptConfig{
		Input: fileBuffer,
		Key:   keyBuffer[:gopartgen.KeyLength*2],
	}

	buffer, err := gopartgen.Decrypt(decryptConfig)

	outputFile, err := os.OpenFile(filepath.Join(outputDir, outputFilename), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		slog.Error("Error while opening output file", "outputFile", outputFile, "error", err)
		return err
	}
	defer outputFile.Close()

	slog.Debug("Writing to disk...", "filename", outputFile.Name())
	outputFile.Write(buffer)
	return nil
}
