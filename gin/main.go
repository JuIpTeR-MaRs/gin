package  main
import"github.com/gin-gonic/gin"
func main(){
	router:=gin.Default()
	router.GET("/lock",func(c *gin.Context){
		c.JSON(200,gin.H{
			"学号":"202312070318",
		})
		router.POST("/name",func(c *gin.Context){
		c.JSON(200,gin.H{
			"姓名":"梁嘉乐",
		})
			router.Any("/department",func(c *gin.Context){ 
		c.JSON(200,gin.H{
			"专业":"软件工程",
		})
	})
	})
	})
	
	

	router.Run(":8080")
}