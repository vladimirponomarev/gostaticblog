package main

import (
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"github.com/vladimirponomarev/gostaticblog/internal/assets"
)

// writeReport prints a size table for every file the build wrote: the size
// before and after minification, the size of the pre-compressed variants and
// how much each step saved relative to the previous one.
func writeReport(w io.Writer, files []assets.File) error {
	if len(files) == 0 {
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "\nCompression report (each step measured against the previous one):")
	// The trailing tab keeps the last column padded: tabwriter never pads the
	// last cell of a line.
	fmt.Fprintln(tw, "FILE\tORIGINAL\tMINIFIED\tGZIP\tBROTLI\tMINIFY SAVED\tGZIP SAVED\tBROTLI SAVED\t")

	var total assets.File
	for _, file := range files {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t\n",
			file.Path,
			humanBytes(file.Original),
			humanBytes(file.Minified),
			orDash(file.Gzip == 0, humanBytes(file.Gzip)),
			orDash(file.Brotli == 0, humanBytes(file.Brotli)),
			saved(file.Minified, file.Original),
			saved(file.Gzip, file.Minified),
			saved(file.Brotli, file.Minified),
		)

		total.Original += file.Original
		total.Minified += file.Minified
		total.Gzip += file.Gzip
		total.Brotli += file.Brotli
	}

	fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t\n",
		"TOTAL",
		humanBytes(total.Original),
		humanBytes(total.Minified),
		orDash(total.Gzip == 0, humanBytes(total.Gzip)),
		orDash(total.Brotli == 0, humanBytes(total.Brotli)),
		saved(total.Minified, total.Original),
		saved(total.Gzip, total.Minified),
		saved(total.Brotli, total.Minified),
	)
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "Binary assets are copied as-is: no minification, no pre-compression.")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, "XML and plain text (feed.xml, sitemap.xml, robots.txt) are pre-compressed but never minified.")
	return err
}

// humanBytes formats a byte count the way "du -h" does.
func humanBytes(n int64) string {
	switch {
	case n < 1024:
		return strconv.FormatInt(n, 10) + " B"
	case n < 1024*1024:
		return fmt.Sprintf("%.1f kB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}

// saved reports how much smaller after is than before, in percent. A dash
// means "no saving": the sizes are equal or after is not smaller.
func saved(after, before int64) string {
	if before <= 0 || after <= 0 || after >= before {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*(1-float64(after)/float64(before)))
}

func orDash(empty bool, value string) string {
	if empty {
		return "-"
	}
	return value
}
