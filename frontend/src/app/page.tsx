"use client";

import Link from "next/link";
import Image from "next/image";
import { useEffect, useMemo, useState } from "react";
import { apiRequest, type Menu } from "@/lib/api";
import { useCart } from "@/components/cart-provider";
import { useAuth } from "@/components/auth-provider";

export default function HomePage() {
  const { addItem } = useCart();
  const { ready, role } = useAuth();
  const [menus, setMenus] = useState<Menu[]>([]);
  const [category, setCategory] = useState("All");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    apiRequest<Menu[] | null>("/menus")
      .then((result) => {
        if (active) setMenus(result ?? []);
      })
      .catch((requestError: unknown) => {
        if (active) {
          setError(
            requestError instanceof Error
              ? requestError.message
              : "Could not load the menu.",
          );
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  const categories = useMemo(
    () => ["All", ...new Set(menus.map((menu) => menu.category))],
    [menus],
  );
  const visibleMenus = menus.filter(
    (menu) => category === "All" || menu.category === category,
  );

  return (
    <main>
      <section className="hero">
        <div className="hero-content">
          <p className="eyebrow">SEASONAL KITCHEN · NEIGHBORHOOD TABLE</p>
          <h1>Gather around<br />something good.</h1>
          <p className="hero-description">
            Thoughtful ingredients, honest cooking, and a seat waiting for you.
          </p>
          <a className="button button-light" href="#menu">
            Explore the menu <span aria-hidden="true">↓</span>
          </a>
        </div>
        <div className="hero-stamp" aria-hidden="true">
          <span>FRESH</span>
          <strong>EVERY<br />DAY</strong>
          <span>MADE WITH CARE</span>
        </div>
      </section>

      <section className="menu-section" id="menu">
        <div className="section-heading">
          <div>
            <p className="eyebrow">FROM OUR KITCHEN</p>
            <h2>A little something for everyone.</h2>
          </div>
          <p className="muted section-note">
            Prepared fresh, served with a little extra love.
          </p>
        </div>

        {menus.length > 0 && (
          <div className="category-list" aria-label="Filter menu by category">
            {categories.map((item) => (
              <button
                aria-pressed={category === item}
                className={`category-chip${category === item ? " selected" : ""}`}
                key={item}
                onClick={() => setCategory(item)}
                type="button"
              >
                {item}
              </button>
            ))}
          </div>
        )}

        {error ? (
          <p className="notice notice-error" role="alert">{error}</p>
        ) : loading ? (
          <p className="muted loading-state">Setting the table...</p>
        ) : visibleMenus.length === 0 ? (
          <div className="empty-state">
            <h3>The menu is being prepared.</h3>
            <p>Check back soon for something delicious.</p>
          </div>
        ) : (
          <div className="menu-grid">
            {visibleMenus.map((menu, index) => (
              <article className="dish-card" key={menu.id}>
                <Link
                  aria-label={`View ${menu.name}`}
                  className={`dish-art dish-art-${index % 4}${menu.imageUrl ? " has-photo" : ""}`}
                  href={`/menu/${menu.id}`}
                >
                {menu.imageUrl ? (
                  <Image
                    alt=""
                    className="dish-photo"
                    height={600}
                    src={`${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:3000"}${menu.imageUrl}`}
                    unoptimized
                    width={900}
                  />
                ) : (
                  <span>{menu.name.slice(0, 1).toUpperCase()}</span>
                )}
                {menu.discountPercent != null && menu.discountPercent > 0 && (
                  <span className="discount-badge">{menu.discountPercent}% off</span>
                )}
                  {!menu.availability && (
                    <span className="sold-out">Currently unavailable</span>
                  )}
                </Link>
                <div className="dish-info">
                  <div>
                    <p className="dish-category">{menu.category}</p>
                    <h3><Link href={`/menu/${menu.id}`}>{menu.name}</Link></h3>
                  </div>
                  <strong className="dish-price">
                    {menu.discountPercent != null && menu.discountPercent > 0 ? (
                      <>
                        <span className="old-price">${menu.price.toFixed(2)}</span>
                        ${(menu.price * (1 - menu.discountPercent / 100)).toFixed(2)}
                      </>
                    ) : (
                      `$${menu.price.toFixed(2)}`
                    )}
                  </strong>
                </div>
                {ready && role !== "admin" && (
                  <button
                    className="button button-secondary add-to-bag"
                    disabled={!menu.availability}
                    onClick={() => addItem(menu)}
                    type="button"
                  >
                    Add to bag
                  </button>
                )}
              </article>
            ))}
          </div>
        )}
      </section>

      <section className="join-banner">
        <div>
          <p className="eyebrow">A PLACE AT THE TABLE</p>
          <h2>Good meals are better together.</h2>
        </div>
        <Link className="button button-primary" href="/signup">
          Create an account
        </Link>
      </section>
      <footer className="site-footer">
        <span>olive &amp; ember</span>
        <Link href="/admin/login">Restaurant team</Link>
        <span>Made for good company.</span>
      </footer>
    </main>
  );
}
