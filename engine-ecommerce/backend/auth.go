package main
import (
 "strings"
 "time"
 "github.com/gin-gonic/gin"
 "github.com/golang-jwt/jwt/v5"
 "golang.org/x/crypto/bcrypt"
)
type credentials struct { Name string `json:"name"`; Email string `json:"email"`; Password string `json:"password"` }
func (a *App) signup(c *gin.Context) {
 var v credentials
 if c.ShouldBindJSON(&v)!=nil || strings.TrimSpace(v.Name)=="" || !strings.Contains(v.Email,"@") || len(v.Password)<8 { c.JSON(400,gin.H{"error":"Name, valid email and password (8+ characters) required"}); return }
 h,_:=bcrypt.GenerateFromPassword([]byte(v.Password),bcrypt.DefaultCost); var id int64
 e:=a.DB.QueryRow(`INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) RETURNING id`,v.Name,strings.ToLower(v.Email),string(h)).Scan(&id)
 if e!=nil { c.JSON(409,gin.H{"error":"Email already registered"}); return }; t,_:=a.token(id)
 c.JSON(201,gin.H{"token":t,"user":gin.H{"id":id,"name":v.Name,"email":strings.ToLower(v.Email)}})
}
func (a *App) login(c *gin.Context) {
 var v credentials; if c.ShouldBindJSON(&v)!=nil { c.JSON(400,gin.H{"error":"Invalid request"}); return }
 var id int64; var n,email,h string
 e:=a.DB.QueryRow(`SELECT id,name,email,password_hash FROM users WHERE email=$1`,strings.ToLower(v.Email)).Scan(&id,&n,&email,&h)
 if e!=nil || bcrypt.CompareHashAndPassword([]byte(h),[]byte(v.Password))!=nil { c.JSON(401,gin.H{"error":"Incorrect email or password"}); return }
 t,_:=a.token(id); c.JSON(200,gin.H{"token":t,"user":gin.H{"id":id,"name":n,"email":email}})
}
func (a *App) token(id int64)(string,error){ t:=jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{"sub":id,"exp":time.Now().Add(24*time.Hour).Unix()}); return t.SignedString(a.Secret) }
func (a *App) auth() gin.HandlerFunc { return func(c *gin.Context){ raw:=strings.TrimPrefix(c.GetHeader("Authorization"),"Bearer "); t,e:=jwt.Parse(raw,func(t *jwt.Token)(interface{},error){return a.Secret,nil}); if e!=nil||!t.Valid {c.AbortWithStatusJSON(401,gin.H{"error":"Unauthorized"});return}; cl:=t.Claims.(jwt.MapClaims); c.Set("uid",int64(cl["sub"].(float64))); c.Next() } }
func (a *App) me(c *gin.Context){ var id int64;var n,email string;e:=a.DB.QueryRow(`SELECT id,name,email FROM users WHERE id=$1`,c.GetInt64("uid")).Scan(&id,&n,&email);if e!=nil{c.JSON(404,gin.H{"error":"User not found"});return};c.JSON(200,gin.H{"user":gin.H{"id":id,"name":n,"email":email}})}
