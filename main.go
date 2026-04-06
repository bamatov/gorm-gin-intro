package main

import (
	"fmt"
	group "gorm-gin-init/Group"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Student struct {
	gorm.Model
	Name string `json:"name"`
	Age  int    `json:"age"`
}
type StudentUpdate struct {
	Name *string `json:"name"`
	Age  *int    `json:"age"`
}
type GroupUpdate struct {
	Name *string `json:"name"`
}

func main() {
	var student = []Student{}
	r := gin.Default()
	/////////////////////////////////////////////////////////////////////////////////////////////////
	// тестовый роут
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	///////////////////////////////////////////////////////////////////////////////////////////////
	dsn := "host=localhost user=postgres password=bamatov dbname=intocode port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Не удалось подлючиться" + err.Error())
	}
	fmt.Println("Подключено!")
	if err := db.AutoMigrate(&Student{}, &group.Group{}); err != nil {

		fmt.Println(err.Error())
	}
	////////////////////////////////////////////////////////////////////////////////////////////////
	//роут показ студента
	r.GET("/student", func(c *gin.Context) {
		c.JSON(200, student)
	})
	//////////////////////////////////////////////////////////////////////////////////////////////
	//создать/добавить нового студента
	r.POST("/students", func(c *gin.Context) {
		var req Student
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Name == " " || req.Age <= 0 {
			c.JSON(http.StatusBadRequest, "неверно переданны данные")
			return
		} //проверка на переднные данные

		fmt.Println("dwdwdwdwdddd-w---------------", req)
		post, err := CreateStudents(db, req.Name, req.Age)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{
			"message": "Cтудент создан",
			"data":    post})
	})
	///////////////////////////////////////////////////////////////////////////////////////////
	//роут показать студента по ID
	r.GET("/students/:id", func(ctx *gin.Context) {
		idStr := ctx.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid id",
			})
			return
		}

		student, err := GetStudentsId(db, id)
		if err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "student not found",
			})
			return
		}

		ctx.JSON(http.StatusOK, student)
	})
	/////////////////////////////////////////////////////////////////////////////////////
	//Изменить студента
	r.PATCH("/students/:id", func(c *gin.Context) {
		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		student, err := GetStudentsId(db, id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "student not found",
			})
			return
		}

		var req StudentUpdate

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Name != nil {
			student.Name = *req.Name
		}

		if req.Age != nil {
			student.Age = *req.Age
		}

		if err := UpdateStudents(db, id, *student); err != nil {
			c.JSON(http.StatusInternalServerError, err.Error())
			return
		}

		c.JSON(http.StatusOK, student)

	})

	r.DELETE("/students/:id", func(c *gin.Context) {
		deleteStudentByID(c, db)
	}) //роут удалить стдента по id

	r.GET("/students", func(c *gin.Context) {
		getStudents(c, db)
	}) //роут показать всех сдуентов
	/////////////////////////////////////////////////////////////////////////////////////////////////////////////
	//роут создать группу
	r.POST("/groups", func(c *gin.Context) {
		var req group.Group
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.Name == " " {
			c.JSON(http.StatusBadRequest, "неверно переданны данные")
			return
		} //проверка на переднные данные

		fmt.Println("dwdwdwdwdddd-w---------------", req)
		post, err := postGroups(db, req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{
			"message": "Группа создана",
			"data":    post})

	})
	//показать группы
	r.GET("/groups", func(c *gin.Context) {
		getGroups(c, db)
	})
	//показать группу по id
	r.GET("/groups/:id", func(c *gin.Context) {
		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid id",
			})
			return
		}

		group, err := getGroupByID(db, id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "group not found",
			})
			return
		}

		c.JSON(http.StatusOK, group)
	})
	//изменить группу частично
	r.PATCH("/groups/:id", func(c *gin.Context) {
		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		groupData, err := getGroupByID(db, id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "group not found",
			})
			return
		}

		var req GroupUpdate
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Name != nil {
			groupData.Name = *req.Name
		}

		if err := updateGroup(db, *groupData); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, groupData)
	})
	//удалить группу по id
	r.DELETE("/groups/:id", func(c *gin.Context) {
		deleteGroupByID(c, db)
	})

	r.Run("localhost:8080")
}

// ////////////////////////////////////////////////////////////////////////////////////////////
func deleteGroupByID(c *gin.Context, db *gorm.DB) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	result := db.Delete(&group.Group{}, id)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete group",
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "group not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "group deleted",
	})
}

// ////////////////////////////////////////////////////////////////////////////////////////////
func updateGroup(db *gorm.DB, g group.Group) error {
	return db.Save(&g).Error
}

// ////////////////////////////////////////////////////////////////////////////////////////////
func getGroupByID(db *gorm.DB, id int) (*group.Group, error) {
	var g group.Group

	result := db.First(&g, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &g, nil
}

// ////////////////////////////////////////////////////////////////////////////////////////////
func getGroups(c *gin.Context, db *gorm.DB) {
	var groups []group.Group

	result := db.Find(&groups)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch groups",
		})
		return
	}

	c.JSON(http.StatusOK, groups)
}

// ////////////////////////////////////////////////////////////////////////////////////////////
// показать список всех  студентов
func getStudents(c *gin.Context, db *gorm.DB) {
	// var db *gorm.DB
	var student []Student
	// var student []Student
	result := db.Find(&student)

	fmt.Println(result)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, "500 ошибка сервера")
		return
	}

	c.JSON(http.StatusOK, student)
}

// ////////////////////////////////////////////////////////////////////////////////////////////
// удалить студента по id
func deleteStudentByID(c *gin.Context, db *gorm.DB) {
	strid := c.Param("id")
	id, err := strconv.Atoi(strid)
	if err != nil {
		c.JSON(http.StatusBadRequest, "id неправильно передан")
		return
	}
	// var db *gorm.DB
	studD := db.Delete(&Student{}, id)
	if studD.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete student",
		})
		return
	}

	if studD.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "student not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "student deleted",
	})
}

// //////////////////////////////////////////////////////////////////////////////////////////
// Изменить данные студента
func UpdateStudents(db *gorm.DB, id int, student Student) error {

	result := db.Save(&student)

	return result.Error
}

// //////////////////////////////////////////////////////////////////////////////////////////
// показать сдуента по ID
func GetStudentsId(db *gorm.DB, id int) (*Student, error) {
	var student Student
	result := db.First(&student, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &student, nil
}

// /////////////////////////////////////////////////////////////////////////////////////////
// создать/добавить нового студента
func CreateStudents(db *gorm.DB, name string, age int) (Student, error) {

	var student = Student{
		Name: name, Age: age,
	}
	result := db.Create(&student)
	if result.Error != nil {
		return student, result.Error
	}
	fmt.Println("Студент создан!")
	return student, nil
}

// ///////////////////////////////////////////////////////////////////////////////////////////
// создать группу
func postGroups(db *gorm.DB, name string) (group.Group, error) {
	group := group.Group{
		Name: name,
	}
	result := db.Create(&group)
	if result.Error != nil {
		return group, result.Error
	}
	return group, nil
}

/////////////////////////////////////////////////////////////////////////////////////////
