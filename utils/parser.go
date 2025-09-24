package utils

import (
	"encoding/csv"
	"io"
	"strings"
	"time"
)

type Meeting struct {
	Title     string
	StartTime time.Time
	EndTime   time.Time
}

func ParseCSV(content []byte) ([]Meeting, error) {
	r := csv.NewReader(strings.NewReader(string(content)))
	var meetings []Meeting
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		start, _ := time.Parse(time.RFC3339, record[1])
		end, _ := time.Parse(time.RFC3339, record[2])
		meetings = append(meetings, Meeting{
			Title:     record[0],
			StartTime: start,
			EndTime:   end,
		})
	}
	return meetings, nil
}
