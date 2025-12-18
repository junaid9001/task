package main

// import "fmt"

// type Cache struct {
// 	Key   string
// 	Value int
// 	TTL   int
// }

// func Set(c *[]Cache, key string, val, ttl int) {
// 	*c = append(*c, Cache{Key: key, Value: val, TTL: ttl})
// }

// func Get(c *[]Cache, key string) {
// 	for i := 0; i < len(*c); i++ {

// 	}
// }
// func main() {
// 	cache := []Cache{}
// 	Set(&cache, "fr", 1, 1)
// 	Set(&cache, "fo", 1, 1)
// 	Set(&cache, "fi", 1, 1)
// 	fmt.Println(cache)
// }

func Set(mp *map[string]struct {
	val int
	ttl int
}, key string, val int, ttl int) {

	(*mp)[key] = struct {
		val int
		ttl int
	}{}
}

func Get(mp *map[string]struct {
	val int
	ttl int
}, key string) int {
	vall := (*mp)[key]
	return vall.val
}

func Delete(mp *map[string]struct {
	val int
	ttl int
}, key string) {
	Delete(mp, key)
}

func main() {

	mapp := make(map[string]struct {
		val int
		ttl int
	})

}
