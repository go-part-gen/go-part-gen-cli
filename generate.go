package main

import (
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	gopartgen "github.com/go-part-gen/go-partition-generator"
	"github.com/urfave/cli/v3"
)

func ProcessCommandGenerate(ctx context.Context, c *cli.Command) error {
	//	go-part-gen generate [-h] [--version {1,2}] [--outdir OUTDIR] input output size
	version := c.Int(FlagVersionLabel)
	inputFilename := c.StringArg(ArgInputLabel)
	outputFilename := c.StringArg(ArgOutputLabel)
	outputDir := c.String(FlagOutDirLabel)
	size := c.IntArg(ArgSizeLabel)

	encryptConfig := gopartgen.NvsEncryptionKey{Encrypt: false}

	return commonGenerate(size, outputFilename, inputFilename, version, outputDir, encryptConfig)
}

func commonGenerate(size int, outputFilename string, inputFilename string, version int, outputDir string, encryptConfig gopartgen.NvsEncryptionKey) error {
	if size%gopartgen.PageMaxSize != 0 {
		return fmt.Errorf("size must be a multiple of 4096. size=%d", size)
	}

	ext := filepath.Ext(outputFilename)
	if ext != ".bin" {
		slog.Error("Only `.bin` extension allowed in output", "outputFilename", outputFilename)
		return fmt.Errorf("only `.bin` extension allowed in output. outputFilename=%s", outputFilename)
	}

	rows, err := readCsvFile(inputFilename)
	if err != nil {
		return fmt.Errorf("error while reading CSV file. InputFilename=%s, error=%w", inputFilename, err)
	}

	var entries []gopartgen.InputEntry
	for i, row := range rows {
		entry, err := parseRow(row, i, version)
		if err != nil {
			return fmt.Errorf("error while validating row. row=%s, error=%w", row, err)
		}
		if entry != nil {
			entries = append(entries, *entry)
		}
	}

	nvsConfig := gopartgen.NvsGenConfig{Version: gopartgen.Version(version), Size: size}
	buffer, err := gopartgen.Generate(entries, nvsConfig, encryptConfig)
	if err != nil {
		slog.Error("Error while generating partition file", "error", err)
		return err
	}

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

func readCsvFile(inputFile string) ([][]string, error) {
	file, err := os.Open(inputFile)
	if err != nil {
		slog.Error("Unable to open input file", "inputFile", inputFile, "error", err)
		return [][]string{}, err
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	entries, err := csvReader.ReadAll()
	if err != nil {
		slog.Error("Unable to parse input file as CSV", "inputFile", inputFile, "error", err)
		return [][]string{}, err
	}

	return entries, nil
}

func parseRow(row []string, index int, version int) (*gopartgen.InputEntry, error) {
	// key,type,encoding,value
	key := row[0]
	dataType := row[1]
	encoding := row[2]
	value := row[3]

	if index == 0 {
		if key != CsvHeaderKey && dataType != CsvHeaderType && encoding != CsvHeaderEncoding && value != CsvHeaderValue {
			return nil, fmt.Errorf("first line MUST be column header. expected=key,type,encoding,value actual=%s", row)
		} else {
			return nil, nil
		}
	}

	if index == 1 && dataType != CsvTypeNamespaceLabel {
		return nil, fmt.Errorf("first entry MUST be of type namespace. actual=%s", row)
	}

	if len(key) > CsvKeyMaxLength {
		return nil, fmt.Errorf("key length cannot exceed %d chars. actual=%s, length=%d", CsvKeyMaxLength, key, len(key))
	}

	if !slices.Contains(CsvSupportedType[:], dataType) {
		return nil, fmt.Errorf("type not supported. actual=%s, supported=%s", key, CsvSupportedType)
	}

	switch dataType {
	case CsvTypeNamespaceLabel:
		if len(encoding) != 0 || len(value) != 0 {
			return nil, fmt.Errorf("namespace entry must have `encoding` and `value` empty. actual=%s", row)
		}
	case CsvTypeFileLabel:
		if !slices.Contains(CsvSupportedFileEncoding[:], encoding) {
			return nil, fmt.Errorf("encoding not supported for TYPE=file. encoding=%s, supported=%s", encoding, CsvSupportedFileEncoding)
		}
		buffer, err := os.ReadFile(value)
		if err != nil {
			return nil, err
		}
		value = string(buffer)
	default:
		if !slices.Contains(CsvSupportedEncoding[:], encoding) {
			return nil, fmt.Errorf("encoding not supported. encoding=%s, supported=%s", encoding, CsvSupportedEncoding)
		}
	}

	actualLen, err := extractValueLength(dataType, value, encoding)
	slog.Debug("Validating data length...", "actualLen", actualLen)
	if err != nil {
		return nil, err
	}

	maxLen := 0
	if version == 1 {
		maxLen = gopartgen.PageMaxBlobSizeV1
	} else {
		maxLen = gopartgen.PageMaxBlobSizeV2
	}

	if encoding == CsvEncodingStringLabel {
		if actualLen+1 > maxLen { // len()+1 for null terminator
			return nil, fmt.Errorf("value exceed max size for encoding. encoding=%s, version=%d, maxLen=%d, len=%d", encoding, version, maxLen, actualLen+1)
		}
	} else {
		if actualLen > maxLen {
			return nil, fmt.Errorf("value exceed max size for encoding. encoding=%s, version=%d, maxLen=%d, len=%d", encoding, version, maxLen, actualLen)
		}
	}
	return &gopartgen.InputEntry{Type: gopartgen.EntryType(dataType), Key: key, Encoding: encoding, Value: value}, nil
}

func extractValueLength(dataType string, value string, encoding string) (int, error) {
	switch dataType {
	case CsvTypeFileLabel:
		fallthrough // Let the value being handle as a `data` once read
	case CsvTypeDataLabel:
		switch encoding {
		case CsvEncodingBase64Label:
			tmp, err := base64.StdEncoding.DecodeString(value)
			if err != nil {
				return 0, err
			}
			return len(tmp), nil
		case CsvEncodingHex2BinLabel: // hex2bin
			tmp, err := hex.DecodeString(value)
			if err != nil {
				return 0, err
			}
			return len(tmp), nil
		default: // string, binary
			return len(value), nil
		}
	case CsvTypeNamespaceLabel:
		return 0, nil
	default:
		return 0, fmt.Errorf("unknown `type`. type=%s", dataType)
	}
}
