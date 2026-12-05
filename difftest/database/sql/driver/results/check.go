package main

import (
	"database/sql/driver"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(value int64, err error) string {
	message := ""
	if err != nil {
		message = err.Error()
	}
	return fmt.Sprintf("%d:%s", value, message)
}

func main() {
	edges := []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64}
	check.CompareSamples("godiff-sql-driver-results", edges, func(r *rand.Rand, _ int) int64 {
		return int64(r.Uint64())
	}, func(n int64) string {
		return strconv.FormatInt(n, 10)
	}, func(n int64) string {
		result := driver.RowsAffected(n)
		return strings.Join([]string{
			render(result.RowsAffected()), render(result.LastInsertId()),
			render(driver.ResultNoRows.LastInsertId()), render(driver.ResultNoRows.RowsAffected()),
		}, "|")
	}, func(n int64) string {
		return fmt.Sprintf("%d:|0:LastInsertId is not supported by this driver|0:no LastInsertId available after DDL statement|0:no RowsAffected available after DDL statement", n)
	})
}
