package main

import "net/http"

/*
http paketini kullanarak '/users' route için bir HTTP işleyici işlevi tanımladık. İşlev, söz konusu route'a gelen HTTP isteklerine yanıt verir ve bunları
belirli istek yöntemine(get,post) göre işler.

İşleyici işlevi, iki bağımsız değişkeni kabul edecek şekilde tasarlanmıştır: ResponseWriter ve Request.
1-ResponseWriter, verileri client'a yanıt olarak geri göndermeye yardımcı olur.
2-Request, gelen istek hakkında HTTP yönetimi, URL ve başlıklar gibi ayrıntıları içeren yapılandırılmış bir veridir.


NOT: İstek yönetimini tanımlamak ve yöntemin türüne göre farklı kod bloklarını yürütmek amacıyla "switch-case" ifadesi kullandık.
"GET" veya "POST" durumuna göre yöntemi işler. Bu kod özelinde istekler "get veya post" dışında bir şeyse "Error" yapısı devreye girer ve "INVALID REQUEST METHOD" döner.

*/
func main() {

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			// handle get request
		case "POST":
			// handle post request
		default:
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		}
	})
}
