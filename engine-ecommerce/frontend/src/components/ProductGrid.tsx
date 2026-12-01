"use client";
import type {Product} from "@/lib/api";
export default function ProductGrid({products}:{products:Product[]}){
 function add(p:Product){const cart=JSON.parse(localStorage.getItem("engine_cart")||"[]") as {productId:number;name:string;price:number;imageUrl:string;quantity:number}[];const found=cart.find(x=>x.productId===p.id);if(found)found.quantity+=1;else cart.push({productId:p.id,name:p.name,price:p.price,imageUrl:p.imageUrl,quantity:1});localStorage.setItem("engine_cart",JSON.stringify(cart));alert(`${p.name} added to cart`)}
 if(!products.length)return <p className="muted">No products loaded. Start the API and run the Python seeder.</p>;
 return <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-5">{products.map(p=><article className="card" key={p.id}><img src={p.imageUrl} alt={p.name} className="w-full h-48 object-cover"/><div className="p-4"><p className="text-xs uppercase text-brand font-bold">{p.category}</p><h3 className="font-bold mt-2">{p.name}</h3><p className="text-sm muted mt-2 min-h-10">{p.description}</p><div className="flex justify-between mt-4"><b>${p.price.toFixed(2)}</b><span className="text-xs muted">{p.stock} in stock</span></div><button disabled={p.stock<1} onClick={()=>add(p)} className="btn w-full mt-4 disabled:opacity-40">Add to cart</button></div></article>)}</div>
}
