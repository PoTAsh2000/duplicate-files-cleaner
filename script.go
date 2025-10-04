package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const GIGA_BYTES_IN_BYTES int64 = 1000000000

func main() {
	fmt.Println("Starting script ...")
	log_file_name := initiate_new_log_file()
	time.Sleep(10 * time.Second)

	start_path := "G:"
	processed_files_map := map[string]string{}

	var processed_files int64 = 0
	var processed_bytes int64 = 0

	var duplicate_files int64 = 0
	var duplicate_files_size int64 = 0

	var deleted_files int64 = 0
	var deleted_files_size int64 = 0

	var oldest_file_path string = ""
	var oldest_file_date = time.Now()

	walk_error := filepath.Walk(start_path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			logger(LoggingLevel(Error), log_file_name, fmt.Sprintf("%s", err))
		}

		if !info.IsDir() {
			// log information about processed files every X amount of processed files
			log_processed_files(log_file_name, processed_files, processed_bytes, deleted_files, duplicate_files_size, deleted_files, deleted_files_size)
			processed_files++

			// always delete .exe files
			if strings.HasSuffix(path, ".exe") {
				logger(LoggingLevel(Info), log_file_name, fmt.Sprintf("always delete .exe files, deleting .exe file at: %s", path))

				err_delete := os.Remove(path)
				if err_delete != nil {
					logger(LoggingLevel(Error), log_file_name, fmt.Sprintf("Failed to delete file at: %s", path))
				}

				return nil
			}

			// do some stuff with file information
			file_info, _ := os.Stat(path)
			current_file_date := file_info.ModTime()

			if current_file_date.Before(oldest_file_date) {
				oldest_file_path = path
				oldest_file_date = current_file_date
			}

			file_size := file_info.Size()
			processed_bytes += file_size

			// get hash for file content
			file_content_hash, file_hash_error := create_file_content_hash(log_file_name, path)
			if file_hash_error != nil {
				return nil
			}

			// if file (hash) has not been processed before, add it to the processed files map and continue
			existing_path, hash_exists := processed_files_map[file_content_hash]
			if !hash_exists {
				processed_files_map[file_content_hash] = path
				return nil
			}

			// process duplicate files on disk
			logger(LoggingLevel(Warning), log_file_name, fmt.Sprintf("file found before: %s \ncurrent path: %s\nbefore path: %s", file_content_hash, path, existing_path))

			// update logging variables for duplicates
			duplicate_files++
			duplicate_files_size += file_size

			// remove the duplicate file
			err_delete := os.Remove(path)
			if err_delete != nil {
				logger(LoggingLevel(Error), log_file_name, fmt.Sprintf("Failed to delete file at: %s", path))
				return nil
			}

			// update logging variables for deleted files
			deleted_files++
			deleted_files_size += file_size

			return nil
		}

		return nil
	})

	if walk_error != nil {
		logger(LoggingLevel(Error), log_file_name, fmt.Sprintf("%s", walk_error))
	}

	logger(LoggingLevel(Info), log_file_name, fmt.Sprintf(
		"oldest file on disk: %s last modified or created at: %d-%d-%d %d:%d:%d",
		oldest_file_path, oldest_file_date.Year(), oldest_file_date.Month(), oldest_file_date.Day(), oldest_file_date.Hour(), oldest_file_date.Minute(), oldest_file_date.Second(),
	))
}

func create_file_content_hash(log_file_name string, path string) (string, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		logger(LoggingLevel(Error), log_file_name, fmt.Sprintf("%s", err))
	}

	hash := sha256.Sum256(data)
	hash_result := hex.EncodeToString(hash[:])[:64]

	return hash_result, err
}

func log_processed_files(log_file_name string, processed_files int64, processed_bytes int64, duplicate_files int64, duplicate_files_size int64, deleted_files int64, deleted_files_size int64) {
	if processed_files != 0 && processed_files%1000 == 0 {
		var gb_processed float64 = float64(processed_bytes) / float64(GIGA_BYTES_IN_BYTES)
		var gb_on_duplicates = float64(duplicate_files_size) / float64(GIGA_BYTES_IN_BYTES)
		var gb_deleted = float64(deleted_files_size) / float64(GIGA_BYTES_IN_BYTES)

		logger(LoggingLevel(Info), log_file_name, fmt.Sprintf(
			"files processed: %d / %.2f GB, duplicates: %d / %.2f GB, deleted: %d / %.2f GB",
			processed_files, gb_processed, duplicate_files, gb_on_duplicates, deleted_files, gb_deleted,
		))
	}
}

func initiate_new_log_file() string {
	if _, err := os.Stat("logs"); os.IsNotExist(err) {
		dir_mode, _ := strconv.ParseUint("0775", 8, 32)
		_ = os.Mkdir("logs", os.FileMode(dir_mode))
	}

	dtm := time.Now()
	log_file_name := fmt.Sprintf("logs/%d%d%d%d%d%d_logs.txt", dtm.Year(), dtm.Month(), dtm.Day(), dtm.Hour(), dtm.Minute(), dtm.Second())

	_, err := os.OpenFile(log_file_name, os.O_APPEND|os.O_CREATE|os.O_TRUNC, 0644)

	if err != nil {
		panic(fmt.Sprintf("\033[31mFATAL ERROR WHILE APPENDING TO LOG FILE\033[97m: %s", err))
	}

	logger(LoggingLevel(Info), log_file_name, fmt.Sprintf("log file created with name: %s", log_file_name))

	return log_file_name
}

func logger(loggingLevel LoggingLevel, log_file_name string, content string) {
	fmt.Printf("%s %s\n", loggingLevel, content)

	log_file_appender(log_file_name, fmt.Sprintf("%s %s", loggingLevel, content))
}

func log_file_appender(log_file_name string, log_content string) {
	log_file, err := os.OpenFile(log_file_name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		fmt.Printf("\033[31mFATAL ERROR WHILE APPENDING TO LOG FILE\033[97m: %s", err)
	}

	log_file.WriteString(log_content)
}
