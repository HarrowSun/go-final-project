package server

import (
	"fmt"
	"log"
	"net/http"

	"go-final-project/pkg/api"
)

// Запускает веб-сервер и раздаёт файлы из каталога.
func Run(addr string, webDir string) error {
	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	log.Printf("Сервер запущен на http://localhost%s", addr)
	return http.ListenAndServe(addr, nil)
}

// Возвращает адрес для прослушивания.
func Addr(port int) string {
	return fmt.Sprintf(":%d", port)
}
