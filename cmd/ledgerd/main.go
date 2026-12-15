// Command ledgerd serves the canon ledger over HTTP.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/prayush21/project-nalanda/ledger"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7199", "listen address")
	dbPath := flag.String("db", "ledger/ledger.db", "SQLite file (created if missing)")
	flag.Parse()

	s, err := ledger.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	log.Printf("ledger on http://%s (db %s)", *addr, *dbPath)
	log.Fatal(http.ListenAndServe(*addr, ledger.Handler(s)))
}
