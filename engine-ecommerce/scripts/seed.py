import os
import psycopg

dsn = "host={0} port={1} dbname={2} user={3} password={4}".format(
    os.getenv("POSTGRES_HOST","localhost"), os.getenv("POSTGRES_PORT","5432"),
    os.getenv("POSTGRES_DB","engine_store"), os.getenv("POSTGRES_USER","engine"),
    os.getenv("POSTGRES_PASSWORD","engine_dev_password"))
products = [
("Aurora Wireless Headphones","aurora-wireless-headphones","Immersive sound and comfortable ear cushions.","Electronics",89.99,"https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=900",45),
("Minimalist Smart Watch","minimalist-smart-watch","A clean everyday smartwatch with fitness tracking.","Electronics",129.00,"https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=900",30),
("Everyday Backpack","everyday-backpack","A durable backpack with a padded laptop compartment.","Accessories",54.50,"https://images.unsplash.com/photo-1553062407-98eeb64c6a62?w=900",60),
("Classic Running Shoes","classic-running-shoes","Lightweight comfort for daily runs and walks.","Fashion",74.99,"https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=900",25),
("Studio Desk Lamp","studio-desk-lamp","Warm adjustable lighting for your workspace.","Home",39.99,"https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=900",32),
("Ceramic Coffee Mug","ceramic-coffee-mug","A simple ceramic mug for your daily coffee ritual.","Home",14.99,"https://images.unsplash.com/photo-1514228742587-6b1558fcca3d?w=900",100),
("Travel Water Bottle","travel-water-bottle","Reusable insulated bottle for work and travel.","Accessories",22.00,"https://images.unsplash.com/photo-1602143407151-7111542de6e8?w=900",80),
("Mechanical Keyboard","mechanical-keyboard","Tactile typing experience for work and gaming.","Electronics",99.00,"https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=900",20),
("Leather Card Holder","leather-card-holder","Slim everyday card holder with a timeless finish.","Fashion",28.00,"https://images.unsplash.com/photo-1627123424574-724758594e93?w=900",40),
("Modern Lounge Chair","modern-lounge-chair","A comfortable accent chair for modern interiors.","Home",249.00,"https://images.unsplash.com/photo-1505693416388-ac5ce068fe85?w=900",12)
]
posts = [
("How to choose everyday tech","choose-everyday-tech","A practical guide to choosing useful technology.","Focus on features you will use, compare warranties and choose products that fit your workflow."),
("Build a calmer workspace","calmer-workspace","Small changes can make your desk more comfortable.","Good lighting, a clear desk and ergonomic accessories can make focused work easier."),
("A smarter way to shop online","smarter-online-shopping","A few simple habits for confident online shopping.","Check product details, compare prices, review return policies and use secure payment methods.")
]
with psycopg.connect(dsn) as conn:
    with conn.cursor() as cur:
        for p in products:
            cur.execute("INSERT INTO products(name,slug,description,category,price,image_url,stock) VALUES(%s,%s,%s,%s,%s,%s,%s) ON CONFLICT(slug) DO NOTHING",p)
        for p in posts:
            cur.execute("INSERT INTO blog_posts(title,slug,excerpt,content) VALUES(%s,%s,%s,%s) ON CONFLICT(slug) DO NOTHING",p)
    conn.commit()
print("Demo products and blog posts seeded. Create your demo login using the Signup page.")
