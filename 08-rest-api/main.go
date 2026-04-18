// Section 8: REST APIs with Gin
// Java analogy:
//   Gin      = Spring Boot (but no annotations — routing is explicit)
//   c.JSON() = ResponseEntity.ok(body)
//   c.Param  = @PathVariable
//   c.Query  = @RequestParam
//   c.ShouldBindJSON = @RequestBody + bean validation
//
// Setup:
//   cd 08-rest-api && go get github.com/gin-gonic/gin
package main

import "fmt"

func main() {
	// TODO: run `go get github.com/gin-gonic/gin` then implement:
	// r := gin.Default()
	// r.GET("/users/:id", getUser)
	// r.POST("/users", createUser)
	// r.Run(":8080")
	fmt.Println("Section 8: add Gin with `go get github.com/gin-gonic/gin`")
}
