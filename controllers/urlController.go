package controllers

import (
	"math/rand"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var base62 string = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
var originalToShortUrl map[string]string = make(map[string]string)
var shortToOriginalUrl map[string]string = make(map[string]string)
var r = rand.New(rand.NewSource(time.Now().UnixNano()))
var mu sync.RWMutex

type URL struct {
	URL string `json:"url"`
}

func CreateShortUrl(c *gin.Context) {
	var realUrl URL
	if err := c.ShouldBindJSON(&realUrl); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	url := getShortUrl(10, realUrl.URL)
	c.JSON(200, gin.H{"message": "url created successfully", "url": "https://my-website/" + url})
}

func GetOriginalUrl(c *gin.Context) {
	url := c.Param("url")
	originalUrl := retrieveOriginalUrl(url)

	if len(originalUrl) == 0 {
		c.JSON(200, gin.H{"message": "success", "url": "https://my-website/"})
		return
	}

	c.JSON(200, gin.H{"message": "url created successfully", "url": originalUrl})
}

func getShortUrl(length int, url string) string {
	mu.RLock()
	value, ok := originalToShortUrl[url]
	mu.RUnlock()

	if ok {
		return value
	}

	shortUrl := ""
	for i := 0; i < length; i++ {
		idx := r.Intn(len(base62))
		shortUrl += string(base62[idx])
	}

	mu.Lock()
	originalToShortUrl[url] = shortUrl
	shortToOriginalUrl[shortUrl] = url
	mu.Unlock()

	return shortUrl
}

func retrieveOriginalUrl(url string) string {
	mu.RLock()
	value, ok := shortToOriginalUrl[url]
	mu.RUnlock()

	if ok {
		return value
	}

	return ""
}
