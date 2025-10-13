package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	port string
}

type Response struct {
	Result string `json:"result"`
	Error  string `json:"error"`
}

func NewServer(port string) *Server {
	return &Server{port: port}
}

func (s *Server) Start() {
	http.HandleFunc("/add", s.handleAdd)
	http.HandleFunc("/sub", s.handleSub)

	fmt.Printf("Server is running at http://localhost:%s\n", s.port)
	err := http.ListenAndServe(":"+s.port, nil)
	if err != nil {
		fmt.Println("Error:", err)
	}
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	s.calculate(w, r, "add")
}

func (s *Server) handleSub(w http.ResponseWriter, r *http.Request) {
	s.calculate(w, r, "sub")
}

func (s *Server) calculate(w http.ResponseWriter, r *http.Request, op string) {
	numbersParam := r.URL.Query().Get("numbers")
	if numbersParam == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{"", "'numbers' parameter missing"})
		return
	}

	numStrs := strings.Split(numbersParam, ",")
	nums := make([]int64, len(numStrs))
	for i, str := range numStrs {
		n, err := strconv.ParseInt(strings.TrimSpace(str), 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{"", "Invalid number"})
			return
		}
		nums[i] = n
	}

	var result int64
	if op == "add" {
		result = 0
		for _, n := range nums {
			if willOverflowAdd(result, n) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(Response{"", "Overflow"})
				return
			}
			result += n
		}
	} else if op == "sub" {
		if len(nums) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{"", "'numbers' parameter missing"})
			return
		}
		result = nums[0]
		for _, n := range nums[1:] {
			if willOverflowSub(result, n) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(Response{"", "Overflow"})
				return
			}
			result -= n
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Result: fmt.Sprintf("The result of your query is: %d", result),
		Error:  "",
	})
}

func willOverflowAdd(a, b int64) bool {
	if b > 0 && a > math.MaxInt64-b {
		return true
	}
	if b < 0 && a < math.MinInt64-b {
		return true
	}
	return false
}

func willOverflowSub(a, b int64) bool {
	if b > 0 && a < math.MinInt64+b {
		return true
	}
	if b < 0 && a > math.MaxInt64+b {
		return true
	}
	return false
}

func main() {
	server := NewServer("8000")
	server.Start()
}