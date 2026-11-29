"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { apiRequest, type Menu } from "@/lib/api";

export function MenuDetail({ id }: { id: string }) {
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
          <div className="detail-art" aria-hidden="true">
            <span>{menu.name.slice(0, 1).toUpperCase()}</span>
          </div>
          <div className="detail-copy">
            <p className="eyebrow">{menu.category}</p>
            <h1>{menu.name}</h1>
            <p className="detail-price">${menu.price.toFixed(2)}</p>
            <p
              className={
                menu.availability ? "availability" : "availability unavailable"
              }
            >
              {menu.availability ? "Available today" : "Currently unavailable"}
            </p>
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
