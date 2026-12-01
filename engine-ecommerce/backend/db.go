package main
func (a *App) migrate() error {
 _,e:=a.DB.Exec(`CREATE TABLE IF NOT EXISTS users(id BIGSERIAL PRIMARY KEY,name TEXT NOT NULL,email TEXT UNIQUE NOT NULL,password_hash TEXT NOT NULL,created_at TIMESTAMPTZ DEFAULT NOW());
 CREATE TABLE IF NOT EXISTS products(id BIGSERIAL PRIMARY KEY,name TEXT NOT NULL,slug TEXT UNIQUE NOT NULL,description TEXT,category TEXT,price NUMERIC(12,2),image_url TEXT,stock INT DEFAULT 0);
 CREATE TABLE IF NOT EXISTS blog_posts(id BIGSERIAL PRIMARY KEY,title TEXT,slug TEXT UNIQUE,excerpt TEXT,content TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
 CREATE TABLE IF NOT EXISTS contact_messages(id BIGSERIAL PRIMARY KEY,name TEXT,email TEXT,message TEXT,created_at TIMESTAMPTZ DEFAULT NOW());`)
 return e
}
