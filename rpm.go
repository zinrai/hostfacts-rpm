package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

type rpmFacts struct {
	Packages []rpmPackage `json:"packages"`
}

// rpmPackage holds what rpm reports for one installed package, each value
// as it reports it. SourceRPM is the file name of the source package
// ("openssl-3.2.2-6.el9.src.rpm"), not split into a name and a version:
// how to read it is the consumer's call.
type rpmPackage struct {
	Name            string `json:"name"`
	Epoch           string `json:"epoch,omitempty"`
	Version         string `json:"version"`
	Release         string `json:"release"`
	Architecture    string `json:"architecture,omitempty"`
	SourceRPM       string `json:"source_rpm,omitempty"`
	ModularityLabel string `json:"modularity_label,omitempty"`
}

// queryFormat asks rpm for one tab-separated line per package. The
// escapes are rpm's (rpm(8), --queryformat), not Go's. None of these tags
// can hold a tab or a newline.
const queryFormat = `%{NAME}\t%{EPOCH}\t%{VERSION}\t%{RELEASE}\t%{ARCH}\t%{SOURCERPM}\t%{MODULARITYLABEL}\n`

// none is how rpm writes no value: what a query prints for a tag a
// package lacks (formatValue in rpm's lib/headerfmt.c), as the epoch of
// most packages, and what rpm itself stores as the source package of a
// key (makePubkeyHeader in its lib/rpmts.c). A property of that value is
// left out of the record, not handed on: the record's way to say none is
// to have no property, and every consumer would else learn rpm's.
const none = "(none)"

const queryFields = 7

// queryRPM runs rpm -qa, the interface rpm offers to scripts, rather than
// reading /var/lib/rpm, rpm's own database, whose format changed from
// Berkeley DB to SQLite between releases.
func queryRPM() ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("rpm", "-qa", "--queryformat", queryFormat)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("rpm: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	// rpm exits with 0 on a tag it does not know, having printed nothing
	// but its complaint, once for every package: the first says it.
	complaint, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
	if len(out) == 0 && complaint != "" {
		return nil, fmt.Errorf("rpm: %s", complaint)
	}
	return out, nil
}

func valueOf(field string) string {
	if field == none {
		return ""
	}
	return field
}

// parsePackages reads the lines queryFormat asks for. A line of another
// shape stops the run: a package missing from the output would look like
// one not on the host.
func parsePackages(out []byte) ([]rpmPackage, error) {
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, errors.New("rpm reported no package")
	}
	packages := make([]rpmPackage, 0, len(lines))
	for n, line := range lines {
		f := strings.Split(line, "\t")
		if len(f) != queryFields || f[0] == "" || f[2] == "" || f[3] == "" {
			return nil, fmt.Errorf("rpm line %d: want %d fields with a name, a version and a release: %q", n+1, queryFields, line)
		}
		packages = append(packages, rpmPackage{
			Name:            f[0],
			Epoch:           valueOf(f[1]),
			Version:         f[2],
			Release:         f[3],
			Architecture:    valueOf(f[4]),
			SourceRPM:       valueOf(f[5]),
			ModularityLabel: valueOf(f[6]),
		})
	}
	// Sorted here, not left to rpm, so that two runs on an unchanged host
	// print the same line apart from generated_at whatever its order. By
	// every field, not the name alone: a host may hold several kernels.
	slices.SortFunc(packages, func(a, b rpmPackage) int {
		return cmp.Or(
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.Architecture, b.Architecture),
			cmp.Compare(a.Epoch, b.Epoch),
			cmp.Compare(a.Version, b.Version),
			cmp.Compare(a.Release, b.Release),
		)
	})
	return packages, nil
}
