// Section 10: Database Layer — PostgreSQL + GORM or sqlx
// Java analogy:
//   GORM  = Hibernate / Spring Data JPA (ORM, struct tags as annotations)
//   sqlx  = Spring JDBC / MyBatis (closer to raw SQL, more control)
//   *sql.DB = DataSource with connection pool (configure MaxOpenConns like HikariCP)
//
// Setup (pick one):
//   cd 10-database && go get gorm.io/gorm gorm.io/driver/postgres
//   cd 10-database && go get github.com/jmoiron/sqlx github.com/lib/pq
package main

import "fmt"

func main() {
	// TODO: connect to Postgres and implement:
	//   - Create table via GORM AutoMigrate (like Flyway/Liquibase but simpler)
	//   - CRUD operations
	//   - Proper connection pooling: db.SetMaxOpenConns, SetMaxIdleConns, SetConnMaxLifetime
	fmt.Println("Section 10: add GORM with `go get gorm.io/gorm gorm.io/driver/postgres`")
}
