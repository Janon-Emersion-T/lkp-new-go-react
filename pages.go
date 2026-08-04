package main

import "strings"

type Page struct {
	Title       string
	Path        string
	Template    string
	ParentTitle string
	ParentPath  string
}

type NavGroup struct {
	Title string
	Path  string
	Items []NavItem
}

type NavItem struct {
	Title string
	Path  string
}

type SiteData struct {
	Pages      []Page
	Navigation []NavGroup
	PageIndex  map[string]Page
}

func buildSite() SiteData {
	pages := []Page{
		{Title: "Home", Path: "/"},
		{Title: "About Us", Path: "/about-us"},
		{Title: "Our Story", Path: "/about-us/our-story", ParentTitle: "About Us", ParentPath: "/about-us"},
		{Title: "Why LKP", Path: "/about-us/why-lkp", ParentTitle: "About Us", ParentPath: "/about-us"},
		{Title: "Technologies", Path: "/about-us/technologies", ParentTitle: "About Us", ParentPath: "/about-us"},
		{Title: "Our Process", Path: "/about-us/our-process", ParentTitle: "About Us", ParentPath: "/about-us"},
		{Title: "Careers", Path: "/about-us/careers", ParentTitle: "About Us", ParentPath: "/about-us"},
		{Title: "Services", Path: "/services"},
		{Title: "Web Development", Path: "/services/web-development", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "Custom Software Development", Path: "/services/custom-software-development", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "Mobile App Development", Path: "/services/mobile-app-development", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "Digital Marketing", Path: "/services/digital-marketing", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "AI & Automation", Path: "/services/ai-automation", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "Cloud & Infrastructure", Path: "/services/cloud-infrastructure", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "UI/UX Design", Path: "/services/ui-ux-design", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "IT Consulting", Path: "/services/it-consulting", ParentTitle: "Services", ParentPath: "/services"},
		{Title: "Industries", Path: "/industries"},
		{Title: "Healthcare", Path: "/industries/healthcare", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Education", Path: "/industries/education", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Hospitality", Path: "/industries/hospitality", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Retail", Path: "/industries/retail", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Construction", Path: "/industries/construction", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Manufacturing", Path: "/industries/manufacturing", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Logistics", Path: "/industries/logistics", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Legal", Path: "/industries/legal", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Finance", Path: "/industries/finance", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "View All Industries", Path: "/industries/view-all", ParentTitle: "Industries", ParentPath: "/industries"},
		{Title: "Case Studies", Path: "/case-studies"},
		{Title: "All Case Studies", Path: "/case-studies/all", ParentTitle: "Case Studies", ParentPath: "/case-studies"},
		{Title: "Web Development", Path: "/case-studies/web-development", ParentTitle: "Case Studies", ParentPath: "/case-studies"},
		{Title: "Software Development", Path: "/case-studies/software-development", ParentTitle: "Case Studies", ParentPath: "/case-studies"},
		{Title: "Mobile Apps", Path: "/case-studies/mobile-apps", ParentTitle: "Case Studies", ParentPath: "/case-studies"},
		{Title: "Digital Marketing", Path: "/case-studies/digital-marketing", ParentTitle: "Case Studies", ParentPath: "/case-studies"},
		{Title: "AI & Automation", Path: "/case-studies/ai-automation", ParentTitle: "Case Studies", ParentPath: "/case-studies"},
		{Title: "Insights", Path: "/insights"},
		{Title: "Articles", Path: "/insights/articles", ParentTitle: "Insights", ParentPath: "/insights"},
		{Title: "Guides", Path: "/insights/guides", ParentTitle: "Insights", ParentPath: "/insights"},
		{Title: "News", Path: "/insights/news", ParentTitle: "Insights", ParentPath: "/insights"},
		{Title: "Tutorials", Path: "/insights/tutorials", ParentTitle: "Insights", ParentPath: "/insights"},
		{Title: "Resources", Path: "/insights/resources", ParentTitle: "Insights", ParentPath: "/insights"},
		{Title: "Service Areas", Path: "/service-areas"},
		{Title: "Global", Path: "/service-areas/global", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "United Kingdom", Path: "/service-areas/united-kingdom", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "United States", Path: "/service-areas/united-states", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Canada", Path: "/service-areas/canada", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Australia", Path: "/service-areas/australia", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Germany", Path: "/service-areas/germany", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "France", Path: "/service-areas/france", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "New Zealand", Path: "/service-areas/new-zealand", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Norway", Path: "/service-areas/norway", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Singapore", Path: "/service-areas/singapore", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "UAE", Path: "/service-areas/uae", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Sri Lanka", Path: "/service-areas/sri-lanka", ParentTitle: "Service Areas", ParentPath: "/service-areas"},
		{Title: "Contact", Path: "/contact"},
		{Title: "Contact Us", Path: "/contact/contact-us", ParentTitle: "Contact", ParentPath: "/contact"},
		{Title: "Request a Quote", Path: "/contact/request-a-quote", ParentTitle: "Contact", ParentPath: "/contact"},
		{Title: "Support", Path: "/contact/support", ParentTitle: "Contact", ParentPath: "/contact"},
	}

	navigation := []NavGroup{
		{
			Title: "About Us",
			Path:  "/about-us",
			Items: []NavItem{
				{Title: "Our Story", Path: "/about-us/our-story"},
				{Title: "Why LKP", Path: "/about-us/why-lkp"},
				{Title: "Technologies", Path: "/about-us/technologies"},
				{Title: "Our Process", Path: "/about-us/our-process"},
				{Title: "Careers", Path: "/about-us/careers"},
			},
		},
		{
			Title: "Services",
			Path:  "/services",
			Items: []NavItem{
				{Title: "Web Development", Path: "/services/web-development"},
				{Title: "Custom Software Development", Path: "/services/custom-software-development"},
				{Title: "Mobile App Development", Path: "/services/mobile-app-development"},
				{Title: "Digital Marketing", Path: "/services/digital-marketing"},
				{Title: "AI & Automation", Path: "/services/ai-automation"},
				{Title: "Cloud & Infrastructure", Path: "/services/cloud-infrastructure"},
				{Title: "UI/UX Design", Path: "/services/ui-ux-design"},
				{Title: "IT Consulting", Path: "/services/it-consulting"},
			},
		},
		{
			Title: "Industries",
			Path:  "/industries",
			Items: []NavItem{
				{Title: "Healthcare", Path: "/industries/healthcare"},
				{Title: "Education", Path: "/industries/education"},
				{Title: "Hospitality", Path: "/industries/hospitality"},
				{Title: "Retail", Path: "/industries/retail"},
				{Title: "Construction", Path: "/industries/construction"},
				{Title: "Manufacturing", Path: "/industries/manufacturing"},
				{Title: "Logistics", Path: "/industries/logistics"},
				{Title: "Legal", Path: "/industries/legal"},
				{Title: "Finance", Path: "/industries/finance"},
				{Title: "View All Industries", Path: "/industries/view-all"},
			},
		},
		{
			Title: "Case Studies",
			Path:  "/case-studies",
			Items: []NavItem{
				{Title: "All Case Studies", Path: "/case-studies/all"},
				{Title: "Web Development", Path: "/case-studies/web-development"},
				{Title: "Software Development", Path: "/case-studies/software-development"},
				{Title: "Mobile Apps", Path: "/case-studies/mobile-apps"},
				{Title: "Digital Marketing", Path: "/case-studies/digital-marketing"},
				{Title: "AI & Automation", Path: "/case-studies/ai-automation"},
			},
		},
		{
			Title: "Insights",
			Path:  "/insights",
			Items: []NavItem{
				{Title: "Articles", Path: "/insights/articles"},
				{Title: "Guides", Path: "/insights/guides"},
				{Title: "News", Path: "/insights/news"},
				{Title: "Tutorials", Path: "/insights/tutorials"},
				{Title: "Resources", Path: "/insights/resources"},
			},
		},
		{
			Title: "Service Areas",
			Path:  "/service-areas",
			Items: []NavItem{
				{Title: "Global", Path: "/service-areas/global"},
				{Title: "United Kingdom", Path: "/service-areas/united-kingdom"},
				{Title: "United States", Path: "/service-areas/united-states"},
				{Title: "Canada", Path: "/service-areas/canada"},
				{Title: "Australia", Path: "/service-areas/australia"},
				{Title: "Germany", Path: "/service-areas/germany"},
				{Title: "France", Path: "/service-areas/france"},
				{Title: "New Zealand", Path: "/service-areas/new-zealand"},
				{Title: "Norway", Path: "/service-areas/norway"},
				{Title: "Singapore", Path: "/service-areas/singapore"},
				{Title: "UAE", Path: "/service-areas/uae"},
				{Title: "Sri Lanka", Path: "/service-areas/sri-lanka"},
			},
		},
		{
			Title: "Contact",
			Path:  "/contact",
			Items: []NavItem{
				{Title: "Contact Us", Path: "/contact/contact-us"},
				{Title: "Request a Quote", Path: "/contact/request-a-quote"},
				{Title: "Support", Path: "/contact/support"},
			},
		},
	}

	pageIndex := make(map[string]Page, len(pages))
	for i := range pages {
		pages[i].Template = templateNameForPath(pages[i].Path)
		page := pages[i]
		pageIndex[page.Path] = page
	}

	return SiteData{
		Pages:      pages,
		Navigation: navigation,
		PageIndex:  pageIndex,
	}
}

func templateNameForPath(path string) string {
	if path == "/" {
		return "landing/pages/home"
	}

	name := "landing/pages" + path
	if !strings.Contains(strings.TrimPrefix(path, "/"), "/") {
		return name + "/index"
	}

	return name
}

func chunkNavGroups(groups []NavGroup, chunkSize int) [][]NavGroup {
	if chunkSize <= 0 {
		return nil
	}

	chunks := make([][]NavGroup, 0, (len(groups)+chunkSize-1)/chunkSize)
	for start := 0; start < len(groups); start += chunkSize {
		end := start + chunkSize
		if end > len(groups) {
			end = len(groups)
		}
		chunks = append(chunks, groups[start:end])
	}

	return chunks
}
