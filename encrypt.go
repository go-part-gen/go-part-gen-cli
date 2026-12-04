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

func ProcessCommandEncrypt(ctx context.Context, c *cli.Command) error {
	inputKeyFile := c.String(FlagInputKeyLabel)
	keygen := c.Bool(FlagKeygenLabel)
	keyFile := c.String(FlagKeyfileLabel)

	version := c.Int(FlagVersionLabel)
	size := c.IntArg(ArgSizeLabel)

	inputFilename := c.StringArg(ArgInputLabel)
	outputFilename := c.StringArg(ArgOutputLabel)
	outputDir := c.String(FlagOutDirLabel)

	inputHmacKeyFile := c.String(FlagKpHmacInputkey)
	outputHmacFileName := c.String(FlagKpHmacKeyfile)

	if !keygen && len(inputKeyFile) == 0 {
		return fmt.Errorf("--keygen or --inputkey argument needed.")
	} else if keygen && len(inputKeyFile) != 0 {
		return fmt.Errorf("--keygen and --inputkey not allowed simultaneously.")
	} else if len(keyFile) != 0 && len(inputKeyFile) != 0 {
		slog.Warn("--inputkey argument is given. --keyfile argument will be ignored...")
	}

	keyConfig := gopartgen.NvsKeyConfig{
		ProtectHmac:  c.Bool(FlagKeyProtectHMAC),
		GenerateHmac: c.Bool(FlagKpHmacKeygen),
	}

	if keyConfig.ProtectHmac {
		buffer, err := readHmacKey(inputHmacKeyFile)
		if err != nil {
			return err
		}
		keyConfig.HmacKey = buffer[:gopartgen.KeyLength]
	}
	if keyConfig.GenerateHmac {
		err := writeHmacToDisk(outputDir, outputHmacFileName, keyConfig)
		if err != nil {
			return err
		}
	}

	encryptConfig := gopartgen.NvsEncryptionKey{
		Encrypt: true,
		Config:  keyConfig,
	}

	if len(inputKeyFile) != 0 {
		encryptionKey, err := readEncryptionKey(inputKeyFile)
		if err != nil {
			return err
		}
		encryptConfig.Key = encryptionKey
	}

	return commonGenerate(size, outputFilename, inputFilename, version, outputDir, encryptConfig)
}

func readEncryptionKey(inputKeyFile string) ([]byte, error) {
	ext := filepath.Ext(inputKeyFile)
	if ext != ".bin" {
		return nil, fmt.Errorf("only `.bin` extension allowed in inputKey. inputKeyFile=%s", inputKeyFile)
	}
	key, err := os.ReadFile(inputKeyFile)
	if err != nil {
		return nil, err
	}
	return key[:64], nil

}

func writeHmacToDisk(outputDir string, outputHmacFileName string, keyConfig gopartgen.NvsKeyConfig) error {
	outputKeyfilePath := filepath.Join(outputDir, outputHmacFileName)
	slog.Debug("writing HMAC to file", "outputKeyfilePath", outputKeyfilePath)
	err := os.WriteFile(outputKeyfilePath, keyConfig.HmacKey, 0644)
	if err != nil {
		slog.Error("Error while writing HMAC key", "error", err)
		return err
	}
	return nil
}

func readHmacKey(inputHmacKeyFile string) ([]byte, error) {
	if len(inputHmacKeyFile) == 0 {
		return nil, fmt.Errorf("hmac Key input file (HMAC-based encryption scheme) missing!")
	}
	slog.Debug("reading HMAC from file", "inputHmacKeyFile", inputHmacKeyFile)
	buffer, err := os.ReadFile(inputHmacKeyFile)
	if err != nil {
		return nil, err
	}
	return buffer, nil
}
