package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCafeNegative тестовая функция для проверки негативных сценариев — запросов, на которые сервер должен возвращать ошибку.
func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

// TestCafeWhenOk тестовая функция проверяет, что обработчик возвращает код ответа 200, когда все параметры запроса указаны верно.
func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

// TestCafeCount тестовая функция проверяет работу сервера при разных значениях параметра count;
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requestsMoscow := []struct {
		count int //передаваемое значение count
		want  int //ожидаемое значение кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}
	requestsTula := []struct {
		count int //передаваемое значение count
		want  int //ожидаемое значение кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["tula"])},
	}
	for _, v := range requestsMoscow {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/cafe?count=%d&city=moscow", v.count), nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		sliceCafe := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		if sliceCafe[0] == "" {
			sliceCafe = []string{}
		}
		assert.Equal(t, v.want, len(sliceCafe))
	}
	for _, v := range requestsTula {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/cafe?count=%d&city=tula", v.count), nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		sliceCafe := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		if sliceCafe[0] == "" {
			sliceCafe = []string{}
		}
		assert.Equal(t, v.want, len(sliceCafe))
	}
}

// TestCafeSearch тестовая функция проверяет результат поиска кафе по указанной подстроке в параметре search.
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	request := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, v := range request {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/cafe?city=moscow&search=%s", v.search), nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		sliceCafe := strings.Split(strings.ToLower(strings.TrimSpace(response.Body.String())), ",")
		if sliceCafe[0] == "" {
			sliceCafe = []string{}
		}
		var count int
		for _, stringCafe := range sliceCafe {
			if strings.Contains(stringCafe, v.search) {
				count++
			}
		}
		assert.Equal(t, v.wantCount, count)
	}
}
