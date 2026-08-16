package metricexport

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func EncodeOpenMetrics(batch Batch) string {
	var builder strings.Builder
	for _, metric := range batch.Metrics {
		builder.WriteString(metric.Name)
		if len(metric.Labels) > 0 {
			keys := make([]string, 0, len(metric.Labels))
			for key := range metric.Labels {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			builder.WriteByte('{')
			for index, key := range keys {
				if index > 0 {
					builder.WriteByte(',')
				}
				builder.WriteString(key)
				builder.WriteString("=\"")
				builder.WriteString(escapeLabel(metric.Labels[key]))
				builder.WriteByte('"')
			}
			builder.WriteByte('}')
		}
		builder.WriteByte(' ')
		builder.WriteString(strconv.FormatFloat(metric.Value, 'g', -1, 64))
		builder.WriteByte(' ')
		builder.WriteString(fmt.Sprint(metric.Timestamp.UnixMilli()))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func escapeLabel(value string) string {
	return strings.NewReplacer(
		"\\", "\\\\",
		"\n", "\\n",
		"\"", "\\\"",
	).Replace(value)
}
