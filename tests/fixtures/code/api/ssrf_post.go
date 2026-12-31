package main

func fetch(r *http.Request) {
	http.Get(r.PostFormValue("u"))
	http.Head(req.PostFormValue("u"))
	http.Get(r.FormValue("u"))
	http.Get("https://example.com")
}
