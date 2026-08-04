package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type PageData struct {
	Page       Page
	Navigation []NavGroup
	Year       int
}

func main() {
	site := buildSite()
	pageTemplate := template.Must(loadTemplates("templates/landing"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8079"
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	registerPageRoutes(mux, pageTemplate, site)

	addr := ":" + port
	log.Printf("listening on http://localhost:%s", port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func registerPageRoutes(mux *http.ServeMux, tmpl *template.Template, site SiteData) {
	renderPage := func(w http.ResponseWriter, page Page) {
		if err := tmpl.ExecuteTemplate(w, "landing-base", PageData{
			Page:       page,
			Navigation: site.Navigation,
			Year:       time.Now().Year(),
		}); err != nil {
			http.Error(w, "template render failed", http.StatusInternalServerError)
			log.Printf("template execute for %s: %v", page.Path, err)
		}
	}

	for _, page := range site.Pages {
		if page.Path == "/" {
			continue
		}

		currentPage := page
		mux.HandleFunc(currentPage.Path, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != currentPage.Path {
				http.NotFound(w, r)
				return
			}

			renderPage(w, currentPage)
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		page, ok := site.PageIndex[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}

		renderPage(w, page)
	})
}

func loadTemplates(root string) (*template.Template, error) {
	var tmpl *template.Template
	funcMap := template.FuncMap{
		"render": func(name string, data any) template.HTML {
			if tmpl == nil {
				return ""
			}

			var buf bytes.Buffer
			if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
				log.Printf("template render helper for %s: %v", name, err)
				return ""
			}

			return template.HTML(buf.String())
		},
	}

	matches := make([]string, 0, 64)
	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".html" {
			matches = append(matches, path)
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Strings(matches)
	tmpl, err := template.New("landing").Funcs(funcMap).ParseFiles(matches...)
	return tmpl, err
}
