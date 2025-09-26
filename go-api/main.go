package main

import (
	"bytes"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type MatrixRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

type NamedMatrix struct {
	Name string        `json:"name"`
	Data [][]float64   `json:"data"`
}

type StatsResponse struct {
	Max float64  `json:"max"`
	Min float64  `json:"min"`
	Avg float64  `json:"avg"`
	Sum float64  `json:"sum"`
	DiagonalMatrices []string `json:"diagonalMatrices"`
}

type CombinedResponse struct {
	Q     [][]float64  `json:"Q"`
	R     [][]float64  `json:"R"`
	Stats StatsResponse `json:"stats"`
}

func main() {
	app := fiber.New()
	app.Use(cors.New())

	app.Post("/qr", func(c *fiber.Ctx) error {
		var req MatrixRequest
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid JSON")
		}
		A := req.Matrix
		if len(A) == 0 || len(A[0]) == 0 {
			return fiber.NewError(fiber.StatusBadRequest, "matrix must be non-empty")
		}
		m := len(A)
		n := len(A[0])
		for i := 1; i < m; i++ {
			if len(A[i]) != n {
				return fiber.NewError(fiber.StatusBadRequest, "matrix must be rectangular")
			}
		}
		if m < n {
			return fiber.NewError(fiber.StatusBadRequest, "matrix must have rows >= columns")
		}
		Q, R := qrDecomposition(A)
		nodeURL := os.Getenv("NODE_API_URL")
		if nodeURL == "" {
			nodeURL = "http://node-api:3000/stats"
		}
		payload := struct {
			Matrices []NamedMatrix `json:"matrices"`
		}{Matrices: []NamedMatrix{{Name: "Q", Data: Q}, {Name: "R", Data: R}}}
		body, err := json.Marshal(payload)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "marshal error")
		}
		resp, err := http.Post(nodeURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return fiber.NewError(fiber.StatusBadGateway, "node api error")
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fiber.NewError(fiber.StatusBadGateway, "node api status")
		}
		var stats StatsResponse
		if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
			return fiber.NewError(fiber.StatusBadGateway, "decode error")
		}
		return c.Status(fiber.StatusOK).JSON(CombinedResponse{Q: Q, R: R, Stats: stats})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(app.Listen(":" + port))
}

func qrDecomposition(A [][]float64) ([][]float64, [][]float64) {
	m := len(A)
	n := len(A[0])
	Q := make([][]float64, m)
	for i := range Q {
		Q[i] = make([]float64, n)
	}
	R := make([][]float64, n)
	for i := range R {
		R[i] = make([]float64, n)
	}
	V := make([][]float64, n)
	for j := 0; j < n; j++ {
		V[j] = make([]float64, m)
		for i := 0; i < m; i++ {
			V[j][i] = A[i][j]
		}
	}
	for j := 0; j < n; j++ {
		for k := 0; k < j; k++ {
			R[k][j] = dot(getCol(Q, k), V[j])
			for i := 0; i < m; i++ {
				V[j][i] -= R[k][j] * Q[i][k]
			}
		}
		for k := 0; k < j; k++ {
			r := dot(getCol(Q, k), V[j])
			R[k][j] += r
			for i := 0; i < m; i++ {
				V[j][i] -= r * Q[i][k]
			}
		}
		R[j][j] = norm(V[j])
		if R[j][j] == 0 {
			for i := 0; i < m; i++ {
				Q[i][j] = 0
			}
		} else {
			for i := 0; i < m; i++ {
				Q[i][j] = V[j][i] / R[j][j]
			}
		}
	}
	return Q, R
}

func dot(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func norm(a []float64) float64 {
	return math.Sqrt(dot(a, a))
}

func getCol(M [][]float64, j int) []float64 {
	col := make([]float64, len(M))
	for i := range M {
		col[i] = M[i][j]
	}
	return col
}
