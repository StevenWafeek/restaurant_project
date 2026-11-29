"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth-provider";

export function SiteHeader() {
  const { ready, role, signOut } = useAuth();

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
        {ready && role === "admin" ? (
          <>
            <Link href="/admin/dashboard">Dashboard</Link>
            <button className="nav-button" onClick={signOut} type="button">
              Sign out
            </button>
          </>
        ) : ready && role === "user" ? (
          <button className="nav-button" onClick={signOut} type="button">
            Sign out
          </button>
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
