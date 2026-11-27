package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"carcraft-ai"
)

// Service represents an automotive service offered by CarCraft
type Service struct {
	Title       string
	Description string
	IconURL     string
}

// Review represents a customer review
type Review struct {
	CustomerName string
	Rating       int
	Feedback     string
}

// TeamMember represents a founder/team member
type TeamMember struct {
	Name     string
	Role     string
	ImageURL string
}

// PageData represents the variables passed to the HTML template
type PageData struct {
	Title       string
	Services    []Service
	Reviews     []Review
	TeamMembers []TeamMember
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	services := []Service{
		{
			Title:       "Custom Lighting",
			Description: "Enhance your driving visual signature with custom LED systems, advanced interior ambient lighting, and high-quality bulb upgrades.",
			IconURL:     "https://images.unsplash.com/photo-1563720223185-11003d516935?w=500&auto=format&fit=crop&q=60",
		},
		{
			Title:       "Premium Audio & Touchscreens",
			Description: "Professional installation of advanced touchscreen infotainment systems, speakers, subwoofers, and full car audio enhancements.",
			IconURL:     "https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=500&auto=format&fit=crop&q=60",
		},
		{
			Title:       "Premium Accessories",
			Description: "A wide collection of seat covers, custom floor mats, dashcams, alloy wheels, and detailing accessories for ultimate cabin comfort.",
			IconURL:     "https://images.unsplash.com/photo-1552519507-da3b142c6e3d?w=500&auto=format&fit=crop&q=60",
		},
	}

	teamMembers := []TeamMember{
		{
			Name:     "Riyaz Kukkad",
			Role:     "Co-Founder & Styling Specialist",
			ImageURL: "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=300&auto=format&fit=crop&q=60",
		},
		{
			Name:     "Inayat Sekh",
			Role:     "Co-Founder & Audio Customization Lead",
			ImageURL: "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=300&auto=format&fit=crop&q=60",
		},
	}

	reviews := []Review{
		{
			CustomerName: "Sarah M.",
			Rating:       5,
			Feedback:     "Absolutely stunning work on my car's audio system. The detail and clarity is second to none!",
		},
		{
			CustomerName: "David K.",
			Rating:       5,
			Feedback:     "Had custom ambient lighting installed. It looks factory-made and fits the cockpit perfectly.",
		},
		{
			CustomerName: "Alex L.",
			Rating:       5,
			Feedback:     "The ECU tuning completely woke up my engine. Highly recommend these guys for customization.",
		},
	}

	data := PageData{
		Title:       "CarCraft | Premium Automotive Customization",
		Services:    services,
		TeamMembers: teamMembers,
		Reviews:     reviews,
	}

	tmpl, err := template.ParseFiles("Tamplates/index.html")
	if err != nil {
		http.Error(w, "Template not found: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Failed to render template: "+err.Error(), http.StatusInternalServerError)
	}
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Reply string `json:"reply"`
	Error string `json:"error,omitempty"`
}

func chatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	reply, err := carcraftai.AskBot(req.Message)

	response := ChatResponse{}
	if err != nil {
		fmt.Printf("[Chat Error]: %v\n", err)
		response.Error = "Our AI assistant is momentarily offline. Please try again in a moment."
	} else {
		response.Reply = reply
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Serve static files (CSS, JS, images) from the "static" directory
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/chat", chatHandler)
	fmt.Println("Server is starting on http://localhost:8081...")
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}
