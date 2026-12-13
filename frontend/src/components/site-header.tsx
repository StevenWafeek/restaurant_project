"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth-provider";
import { useCart } from "@/components/cart-provider";

export function SiteHeader() {
  const { ready, role, signOut } = useAuth();
  const { itemCount } = useCart();

  return (
    <header className="site-header">
      <Link className="brand" href="/">
        <span className="brand-mark">O</span>
        <span>
          <strong>olive &amp; ember</strong>
          <small>GOOD FOOD, GOOD COMPANY</small>
        </span>
      </Link>
      <nav className="main-nav" aria-label="Main navigation">
        <Link href="/">Our menu</Link>
        {ready && role !== "admin" && (
          <Link aria-label={`Shopping bag, ${itemCount} items`} className="cart-link" href="/cart">
            <svg aria-hidden="true" fill="none" height="18" viewBox="0 0 20 20" width="18">
              <path d="M3 6h14l-1 12H4L3 6Z" stroke="currentColor" strokeWidth="1.7" />
              <path d="M7 7V5a3 3 0 0 1 6 0v2" stroke="currentColor" strokeWidth="1.7" />
            </svg>
            {itemCount > 0 && <span className="cart-count">{itemCount}</span>}
          </Link>
        )}
        {ready && role === "admin" ? (
          <>
            <Link href="/admin/dashboard">Dashboard</Link>
            <button className="nav-button" onClick={signOut} type="button">
              Sign out
            </button>
          </>
        ) : ready && role === "user" ? (
          <>
            <Link href="/profile">My account</Link>
            <button className="nav-button" onClick={signOut} type="button">
              Sign out
            </button>
          </>
        ) : (
          <>
            <Link href="/login">Log in</Link>
            <Link className="nav-cta" href="/signup">
              Join us
            </Link>
          </>
        )}
      </nav>
    </header>
  );
}
