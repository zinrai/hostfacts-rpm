package main

import (
	"encoding/json"
	"io"
	"time"

	"github.com/zinrai/facts-record"
)

// collect returns the one record hostfacts-rpm prints from what rpm
// wrote. It takes that output rather than running rpm, so that tests can
// give it a fixture.
func collect(version, root string, rpmOutput []byte) (record.Record, error) {
	host, machineID, err := record.ReadIdentity(root)
	if err != nil {
		return record.Record{}, err
	}
	packages, err := parsePackages(rpmOutput)
	if err != nil {
		return record.Record{}, err
	}
	return record.Record{
		Kind:            "rpm",
		KindVersion:     1,
		Host:            host,
		MachineID:       machineID,
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
		Producer:        "hostfacts-rpm",
		ProducerVersion: version,
		Data:            &rpmFacts{Packages: packages},
	}, nil
}

func printRecord(w io.Writer, r record.Record) error {
	enc := json.NewEncoder(w)
	// No HTML escaping: it would print "R&D" with the ampersand as a
	// \u escape, valid JSON that grep no longer finds.
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
