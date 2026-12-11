package main

import (
	"slices"
	"strings"
	"testing"
)

// Lines in the shape queryFormat asks for and rpm 4.14 to 4.19 write: two
// kernels of one name (the newer first, so that order by name alone
// shows), a package in two architectures, one with an epoch, one from a
// module stream, and a key, which has no architecture and holds "(none)"
// as its source package.
const rpmOutput = "kernel-core\t(none)\t5.14.0\t611.5.1.el9_7\tx86_64\tkernel-5.14.0-611.5.1.el9_7.src.rpm\t(none)\n" +
	"glibc\t(none)\t2.34\t168.el9_6.23\ti686\tglibc-2.34-168.el9_6.23.src.rpm\t(none)\n" +
	"kernel-core\t(none)\t5.14.0\t570.12.1.el9_6\tx86_64\tkernel-5.14.0-570.12.1.el9_6.src.rpm\t(none)\n" +
	"openssl-libs\t1\t3.2.2\t6.el9_5.1\tx86_64\topenssl-3.2.2-6.el9_5.1.src.rpm\t(none)\n" +
	"glibc\t(none)\t2.34\t168.el9_6.23\tx86_64\tglibc-2.34-168.el9_6.23.src.rpm\t(none)\n" +
	"nodejs\t1\t20.19.5\t1.module_el8.10.0+4045+1a2b3c4d\tx86_64\tnodejs-20.19.5-1.module_el8.10.0+4045+1a2b3c4d.src.rpm\tnodejs:20:8100020250918:aee4e6e4\n" +
	"gpg-pubkey\t(none)\tb86b3716\t61e69f29\t(none)\t(none)\t(none)\n"

func TestEveryPackageIsListedAsRPMReportedIt(t *testing.T) {
	packages, err := parsePackages([]byte(rpmOutput))
	if err != nil {
		t.Fatal(err)
	}

	want := []rpmPackage{
		{Name: "glibc", Version: "2.34", Release: "168.el9_6.23", Architecture: "i686", SourceRPM: "glibc-2.34-168.el9_6.23.src.rpm"},
		{Name: "glibc", Version: "2.34", Release: "168.el9_6.23", Architecture: "x86_64", SourceRPM: "glibc-2.34-168.el9_6.23.src.rpm"},
		{Name: "gpg-pubkey", Version: "b86b3716", Release: "61e69f29"},
		{Name: "kernel-core", Version: "5.14.0", Release: "570.12.1.el9_6", Architecture: "x86_64", SourceRPM: "kernel-5.14.0-570.12.1.el9_6.src.rpm"},
		{Name: "kernel-core", Version: "5.14.0", Release: "611.5.1.el9_7", Architecture: "x86_64", SourceRPM: "kernel-5.14.0-611.5.1.el9_7.src.rpm"},
		{Name: "nodejs", Epoch: "1", Version: "20.19.5", Release: "1.module_el8.10.0+4045+1a2b3c4d", Architecture: "x86_64", SourceRPM: "nodejs-20.19.5-1.module_el8.10.0+4045+1a2b3c4d.src.rpm", ModularityLabel: "nodejs:20:8100020250918:aee4e6e4"},
		{Name: "openssl-libs", Epoch: "1", Version: "3.2.2", Release: "6.el9_5.1", Architecture: "x86_64", SourceRPM: "openssl-3.2.2-6.el9_5.1.src.rpm"},
	}
	if !slices.Equal(packages, want) {
		t.Errorf("packages =\n%+v\nwant\n%+v", packages, want)
	}
}

func TestLineWithoutReleaseStopsTheRun(t *testing.T) {
	_, err := parsePackages([]byte("bash\t\t5.1.8\t\tx86_64\tbash-5.1.8-9.el9.src.rpm\t\n"))

	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("err = %v, want one naming line 1", err)
	}
}

func TestLineOfAnotherShapeStopsTheRun(t *testing.T) {
	_, err := parsePackages([]byte("bash\t\t5.1.8\t9.el9\tx86_64\tbash-5.1.8-9.el9.src.rpm\t\nbash 5.1.8\n"))

	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want one naming line 2", err)
	}
}

// Every rpm system has packages; none means rpm read no database.
func TestNoPackageStopsTheRun(t *testing.T) {
	_, err := parsePackages(nil)

	if err == nil || !strings.Contains(err.Error(), "no package") {
		t.Errorf("err = %v, want one saying no package was reported", err)
	}
}
