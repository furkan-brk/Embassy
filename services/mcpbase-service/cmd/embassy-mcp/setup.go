// Installing the program: opened without arguments (a double click), it
// copies itself to the folder that the dashboard's commands name.
package main

import (
	"bytes"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The node appends its certificate to the download after this mark
// (gateway.SetupCAMark). The last one counts: the program's own text holds
// the mark too.
var caMark = []byte("\n--embassy-node-ca--\n")

func embeddedCA(program []byte) []byte {
	i := bytes.LastIndex(program, caMark)
	if i < 0 {
		return nil
	}
	return program[i+len(caMark):]
}

// trustedRoots reads the certificate file, or the certificate that came with
// the download when no file is given.
func trustedRoots(file string) (*x509.CertPool, error) {
	var cert []byte
	var err error
	if file != "" {
		cert, err = os.ReadFile(file)
	} else {
		var self string
		if self, err = os.Executable(); err == nil {
			cert, err = os.ReadFile(self)
			cert = embeddedCA(cert)
		}
	}
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(cert) {
		return nil, errors.New("Missing or invalid Embassy CA. Download the program from the Embassy panel again")
	}
	return roots, nil
}

// install copies the program to dir. An app may be running the old copy:
// Windows refuses to overwrite it but allows a rename.
func install(self, dir string) (string, error) {
	program, err := os.ReadFile(self)
	if err != nil {
		return "", err
	}
	if !x509.NewCertPool().AppendCertsFromPEM(embeddedCA(program)) {
		return "", errors.New("no node certificate in this file")
	}
	target := filepath.Join(dir, "embassy-mcp.exe")
	if strings.EqualFold(self, target) {
		return target, nil
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "embassy-mcp-old-*.exe"))
	for _, f := range old {
		_ = os.Remove(f) // still running: removed by a later install
	}
	fresh := target + ".new"
	if err = os.WriteFile(fresh, program, 0o700); err != nil {
		return "", err
	}
	aside := filepath.Join(dir, fmt.Sprintf("embassy-mcp-old-%d.exe", time.Now().UnixNano()))
	moved := os.Rename(target, aside) == nil
	if err = os.Rename(fresh, target); err != nil {
		if moved {
			_ = os.Rename(aside, target)
		}
		return "", err
	}
	_ = os.Remove(aside)
	return target, nil
}

func setup() {
	self, err := os.Executable()
	var cache, target string
	if err == nil {
		cache, err = os.UserCacheDir()
	}
	if err == nil {
		target, err = install(self, filepath.Join(cache, "Embassy", "MCP"))
	}
	if err != nil {
		fmt.Println("Embassy bağlantı programı kurulamadı. Dosyayı panelden yeniden indir.")
		fmt.Println("Installation failed. Download the file from the panel again.")
		fmt.Println(err)
	} else {
		fmt.Println("Embassy bağlantı programı kuruldu. Şimdi paneldeki 2. adıma geç.")
		fmt.Println("Installed. Continue with step 2 in the panel.")
		fmt.Println(target)
	}
	fmt.Println("\nKapatmak için Enter. Press Enter to close.")
	_, _ = fmt.Scanln()
	if err != nil {
		os.Exit(1)
	}
}
