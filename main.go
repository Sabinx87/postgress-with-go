package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type Person struct {
	Name     string `json:"name"`
	Phone_no int64  `json:"phone_no"`
	Email    string `json:"email"`
}

var db *sql.DB

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "sabin"
	dbname   = "sabin"
)

func main() {

	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.GET("/", form)
	r.POST("/submit", data_add)

	r.GET("/getall", getall)

	psqlconn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)

	var err error
	db, err = sql.Open("postgres", psqlconn)
	checkerror(err)

	defer db.Close()

	// insertstmt := `CREATE TABLE IF NOT EXISTS me(
	// 	Name VARCHAR(20),
	// 	Phone_no INTEGER,
	// 	Email VARCHAR(20)

	// 	)`
	// insertval := `INSERT INTO  me(Name, Phone_no,Email) VALUES('sabin',989898,'me@email.com')`

	// _, err = db.Exec(insertval)
	// checkerror(err)

	r.Run()

}

func checkerror(err error) {
	if err != nil {
		panic(err)
	}

}

func getall(c *gin.Context) {
	getall := "SELECT * FROM me"
	rows, err := db.Query(getall)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	defer rows.Close()

	var people []Person

	for rows.Next() {
		var p Person
		err := rows.Scan(&p.Name, &p.Phone_no, &p.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
			return
		}
		people = append(people, p)

	}
	c.JSON(http.StatusOK, people)
}

func form(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)

}

func data_add(c *gin.Context) {
	name := c.PostForm("name")
	email := c.PostForm("email")
	// message := c.PostForm("message")
	// action := c.PostForm("button")
	phoneStr := c.PostForm("phone_no")

	phone, err := strconv.ParseInt(phoneStr, 10, 64)

	if err != nil {
		c.JSON(http.StatusNoContent, gin.H{
			"message": "invalid phone  number",
		})
	}

	p := Person{
		Name:     name,
		Email:    email,
		Phone_no: phone,
	}

	_, err = db.Exec(`INSERT INTO me(name,phone_no,email)values($1,$2,$3)`, p.Name, p.Phone_no, p.Email)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": err.Error(),
		})
		return

	}

	c.JSON(http.StatusOK, gin.H{
		"message": "person added sucesfully",
	})
}
