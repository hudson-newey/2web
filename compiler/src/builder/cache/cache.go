package cache

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"time"
)

// TODO: Refactor this a lot better because it is still possible to break this.
func IsCached(inputPath string, outputPath string) bool {
	_, err := os.Stat(outputPath)
	if os.IsNotExist(err) {
		return false
	}

	inputFileInfo, err := os.Stat(inputPath)
	if err != nil {
		panic(err)
	}

	modTime := inputFileInfo.ModTime()
	version := versionHash()
	queryKey := newInOutModKey(version, inputPath, outputPath, modTime)

	conn := dbConnection()

	querySQL := `
	SELECT COUNT(*) FROM ` + buildCacheTableName + ` WHERE in_out_mod = ?;
	`

	var count int
	err = conn.QueryRow(querySQL, queryKey).Scan(&count)
	if err != nil {
		return false
	}

	return count > 0
}

func CacheAsset(inputPath string, outputPath string) {
	inputFileInfo, err := os.Stat(inputPath)
	if err != nil {
		panic(err)
	}

	modTime := inputFileInfo.ModTime()
	version := versionHash()
	cacheKey := newInOutModKey(version, inputPath, outputPath, modTime)

	conn := dbConnection()

	insertSQL := `
	INSERT INTO ` + buildCacheTableName + `(in_out_mod)
	VALUES (?);`

	_, err = conn.Exec(insertSQL, cacheKey)
	if err != nil {
		panic(err)
	}
}

var versionHashCache string = ""

func versionHash() string {
	if versionHashCache != "" {
		return versionHashCache
	}

	exe, _ := os.Executable()
	f, _ := os.Open(exe)
	defer f.Close()

	h := sha256.New()
	io.Copy(h, f)

	fileHash := fmt.Sprintf("%x\n", h.Sum(nil))
	versionHashCache = fileHash
	return fileHash
}

func newInOutModKey(
	versionHash string,
	inputPath string,
	outputPath string,
	modTime time.Time,
) string {
	return versionHash + ":" + inputPath + "->" + outputPath + "@" + modTime.String()
}
