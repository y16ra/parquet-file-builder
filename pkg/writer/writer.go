package writer

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/xitongsys/parquet-go-source/local"
	"github.com/xitongsys/parquet-go/parquet"
	"github.com/xitongsys/parquet-go/writer"

	"github.com/y16ra/parquet-file-builder/pkg/schema"
)

// Write writes dummy data to a Parquet file based on a dynamic schema.
func Write(s *schema.Schema, outputPath string, numRows int) error {
	fw, err := local.NewLocalFileWriter(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create local file writer: %w", err)
	}
	defer fw.Close()

	// Build schema definition for parquet-go from schema.yaml content
	var schemaFields []string
	for _, field := range s.Fields {
		parquetType, err := mapSchemaTypeToParquetType(field.Type)
		if err != nil {
			return err
		}
		schemaFields = append(schemaFields, fmt.Sprintf(`{"Tag": "name=%s, %s, repetitiontype=REQUIRED"}`, field.Name, parquetType))
	}
	schemaJSON := fmt.Sprintf(`{"Tag": "name=parquet_go_root, repetitiontype=REQUIRED", "Fields": [%s]}`, strings.Join(schemaFields, ","))

	pw, err := writer.NewJSONWriter(schemaJSON, fw, 4)
	if err != nil {
		return fmt.Errorf("failed to create parquet writer: %w", err)
	}

	pw.RowGroupSize = 128 * 1024 * 1024 // 128M
	pw.PageSize = 8 * 1024              // 8K
	pw.CompressionType = parquet.CompressionCodec_SNAPPY

	for i := 0; i < numRows; i++ {
		row := make(map[string]interface{})
		for _, field := range s.Fields {
			val, err := generateFakeData(field, i)
			if err != nil {
				return fmt.Errorf("failed to generate fake data for field %s: %w", field.Name, err)
			}
			row[field.Name] = val
		}

		rowBytes, err := json.Marshal(row)
		if err != nil {
			return fmt.Errorf("failed to marshal row to JSON: %w", err)
		}

		if err := pw.Write(rowBytes); err != nil {
			return fmt.Errorf("failed to write row: %w", err)
		}
	}

	if err := pw.WriteStop(); err != nil {
		return fmt.Errorf("failed to stop parquet writer: %w", err)
	}

	log.Printf("Successfully wrote %d rows to %s", numRows, outputPath)
	return nil
}

func mapSchemaTypeToParquetType(schemaType string) (string, error) {
	switch strings.ToUpper(schemaType) {
	case "INT32":
		return "type=INT32", nil
	case "INT64":
		return "type=INT64", nil
	case "FLOAT":
		return "type=FLOAT", nil
	case "DOUBLE":
		return "type=DOUBLE", nil
	case "BOOLEAN":
		return "type=BOOLEAN", nil
	case "UTF8":
		return "type=BYTE_ARRAY, convertedtype=UTF8", nil
	case "TIMESTAMP_MILLIS":
		return "type=INT64, convertedtype=TIMESTAMP_MILLIS", nil
	default:
		return "", fmt.Errorf("unsupported schema type: %s", schemaType)
	}
}

func generateFakeData(field schema.Field, index int) (interface{}, error) {
	switch strings.ToUpper(field.Type) {
	case "INT32":
		return int32(gofakeit.Number(18, 65)), nil
	case "INT64":
		if field.Name == "id" {
			return int64(index),
			nil
		}
		return gofakeit.Int64(), nil
	case "FLOAT":
		return gofakeit.Float32(), nil
	case "DOUBLE":
		return gofakeit.Float64(), nil
	case "BOOLEAN":
		return gofakeit.Bool(), nil
	case "UTF8":
		if field.Name == "name" {
			return gofakeit.Name(), nil
		} else if field.Name == "email" {
			return gofakeit.Email(), nil
		}
		return gofakeit.Word(), nil
	case "TIMESTAMP_MILLIS":
		return gofakeit.Date().UnixMilli(), nil
	default:
		return nil, fmt.Errorf("unsupported schema type for data generation: %s", field.Type)
	}
}
