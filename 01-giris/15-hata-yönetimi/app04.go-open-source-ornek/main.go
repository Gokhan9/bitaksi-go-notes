package main

import (
	"github.com/hashicorp/go-multierror"
)

/*
	PROJE KLASÖRÜNE GİR:

	go mod init modul-adin
	go mod tidy

	SONRA PAKETİ EKLE:

	go get github.com/hashicorp/go-multierror

*/

/*
	HANDLING MULTIPLE ERROR
*/

func main() {

}

func x() error {
	// result başlangıçta nil bir error’dur.
	var result error

	// step1() çalıştırılır, hata dönerse "multierror.Append" ile result içine eklenir.
	// multierror.Append(result, err) eski hataları bozmadan yenisini ekler.
	if err := step1(); err != nil {
		result = multierror.Append(result, err)
	}
	if err := step2(); err != nil {
		result = multierror.Append(result, err)
	}
	// Eğer hiç hata oluşmadıysa result = nil olarak döner.
	return result
}
