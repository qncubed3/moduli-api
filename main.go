package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MasurVeech represents a Masur-Veech volume
type MasurVeech struct {
	Genus        int     `json:"genus"`
	MarkedPoints int     `json:"marked_points"`
	Volume       float64 `json:"volume"`
	Description  string  `json:"description"`
}

// StableGraph represents a stable graph structure
type StableGraph struct {
	Genus        int      `json:"genus"`
	MarkedPoints int      `json:"marked_points"`
	Vertices     int      `json:"vertices"`
	Edges        [][]int  `json:"edges"`
	Automorphisms int     `json:"automorphisms"`
}

// KontsevichPoly represents a Kontsevich polynomial
type KontsevichPoly struct {
	Genus        int       `json:"genus"`
	MarkedPoints int       `json:"marked_points"`
	Coefficients []float64 `json:"coefficients"`
	Degree       int       `json:"degree"`
}

func getMasurVeech(c *gin.Context) {
	g, err := strconv.Atoi(c.Query("g"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid genus parameter"})
		return
	}

	n, err := strconv.Atoi(c.Query("n"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid marked points parameter"})
		return
	}

	// Example computation (replace with actual mathematical data)
	volume := float64(g*g+n) * 3.14159
	
	result := MasurVeech{
		Genus:        g,
		MarkedPoints: n,
		Volume:       volume,
		Description:  "Masur-Veech volume for moduli space",
	}

	c.JSON(http.StatusOK, result)
}

func getStableGraph(c *gin.Context) {
	g, err := strconv.Atoi(c.Query("g"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid genus parameter"})
		return
	}

	n, err := strconv.Atoi(c.Query("n"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid marked points parameter"})
		return
	}

	// Example stable graph structure (replace with actual data)
	vertices := g + n
	edges := [][]int{}
	
	// Create some example edges
	for i := 0; i < vertices-1; i++ {
		edges = append(edges, []int{i, i + 1})
	}

	result := StableGraph{
		Genus:         g,
		MarkedPoints:  n,
		Vertices:      vertices,
		Edges:         edges,
		Automorphisms: 1,
	}

	c.JSON(http.StatusOK, result)
}

func getKontsevichPoly(c *gin.Context) {
	g, err := strconv.Atoi(c.Query("g"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid genus parameter"})
		return
	}

	n, err := strconv.Atoi(c.Query("n"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid marked points parameter"})
		return
	}

	// Example polynomial coefficients (replace with actual data)
	degree := g + n
	coefficients := make([]float64, degree+1)
	for i := 0; i <= degree; i++ {
		coefficients[i] = float64(i+1) * 0.5
	}

	result := KontsevichPoly{
		Genus:        g,
		MarkedPoints: n,
		Coefficients: coefficients,
		Degree:       degree,
	}

	c.JSON(http.StatusOK, result)
}

func main() {
	r := gin.Default()

	// API routes
	r.GET("/masur_veech", getMasurVeech)
	r.GET("/stable_graph", getStableGraph)
	r.GET("/kontsevich_poly", getKontsevichPoly)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Run server on port 8080
	r.Run(":8080")
}
