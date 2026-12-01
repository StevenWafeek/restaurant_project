"use client";

import Link from "next/link";
import Image from "next/image";
import { useEffect, useState } from "react";
import { apiRequest, type Menu } from "@/lib/api";
import { useCart } from "@/components/cart-provider";
import { useAuth } from "@/components/auth-provider";

export function MenuDetail({ id }: { id: string }) {
  const { addItem } = useCart();
  const { ready, role } = useAuth();
  const [menu, setMenu] = useState<Menu | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    apiRequest<Menu>(`/menus/${encodeURIComponent(id)}`)
      .then((result) => {
        if (active) setMenu(result);
      })
      .catch((requestError: unknown) => {
        if (active) {
          setError(
            requestError instanceof Error
              ? requestError.message
              : "Could not load this menu item.",
          );
        }
      });
    return () => {
      active = false;
    };
  }, [id]);

  return (
    <main className="content-page detail-page">
      <Link className="back-link" href="/">
        ← Back to menu
      </Link>
      {error ? (
        <p className="notice notice-error">{error}</p>
      ) : !menu ? (
        <p className="muted">Loading menu item...</p>
      ) : (
        <article className="detail-card">
          <div className={`detail-art${menu.imageUrl ? " has-photo" : ""}`}>
            {menu.imageUrl ? (
              <Image
                alt={menu.name}
                className="detail-photo"
                height={600}
                src={`${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:3000"}${menu.imageUrl}`}
                unoptimized
                width={900}
              />
            ) : (
              <span aria-hidden="true">{menu.name.slice(0, 1).toUpperCase()}</span>
            )}
          </div>
          <div className="detail-copy">
            <p className="eyebrow">{menu.category}</p>
            <h1>{menu.name}</h1>
            <p className="detail-price">
              {menu.discountPercent != null && menu.discountPercent > 0 ? (
                <>
                  <span className="old-price">${menu.price.toFixed(2)}</span>
                  ${(menu.price * (1 - menu.discountPercent / 100)).toFixed(2)}
                  <span className="discount-badge">{menu.discountPercent}% off</span>
                </>
              ) : (
                `$${menu.price.toFixed(2)}`
              )}
            </p>
            <p
              className={
                menu.availability ? "availability" : "availability unavailable"
              }
            >
              {menu.availability ? "Available today" : "Currently unavailable"}
            </p>
            {ready && role !== "admin" && (
              <button
                className="button button-primary"
                disabled={!menu.availability}
                onClick={() => addItem(menu)}
                type="button"
              >
                Add to bag
              </button>
            )}
            <p className="muted">
              Made with care in our kitchen, and best enjoyed around a table
              with people you love.
            </p>
          </div>
        </article>
      )}
    </main>
  );
}
