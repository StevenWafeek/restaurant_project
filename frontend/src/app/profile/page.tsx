"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";
import { apiRequest } from "@/lib/api";

interface ProfileOrder {
  id: number;
  total: number;
  pointsEarned: number;
  pointsSpent: number;
  createdAt: string;
  items: { name: string; quantity: number; unitPrice: number }[];
}

interface Profile {
  email: string;
  points: number;
  orders: ProfileOrder[];
}

const pointsPerMeal = 50;

export default function ProfilePage() {
  const router = useRouter();
  const { ready, role, token } = useAuth();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (ready && role !== "user") {
      router.replace(role === "admin" ? "/admin/dashboard" : "/login");
    }
  }, [ready, role, router]);

  useEffect(() => {
    if (!ready || role !== "user" || !token) return;
    let active = true;
    apiRequest<Profile>("/profile", {}, token)
      .then((result) => {
        if (active) setProfile(result);
      })
      .catch((requestError: unknown) => {
        if (active) {
          setError(
            requestError instanceof Error
              ? requestError.message
              : "Could not load your account.",
          );
        }
      });
    return () => {
      active = false;
    };
  }, [ready, role, token]);

  if (!ready || role !== "user") {
    return <main className="content-page"><p className="muted">Loading your account...</p></main>;
  }

  if (error) {
    return <main className="content-page"><p className="notice notice-error" role="alert">{error}</p></main>;
  }

  if (!profile) {
    return <main className="content-page"><p className="muted">Loading your account...</p></main>;
  }

  const progress = (profile.points % pointsPerMeal) / pointsPerMeal * 100;
  const pointsUntilMeal = pointsPerMeal - (profile.points % pointsPerMeal);

  return (
    <main className="content-page profile-page">
      <div className="page-heading">
        <div>
          <p className="eyebrow">YOUR TABLE, YOUR REWARDS</p>
          <h1>My account</h1>
          <p className="muted">{profile.email}</p>
        </div>
        <Link className="text-link" href="/">Browse the menu →</Link>
      </div>

      <section className="points-card">
        <div>
          <p className="eyebrow">YOUR REWARDS BALANCE</p>
          <p className="points-total">{profile.points}<span> points</span></p>
          <p className="points-description">
            Earn 10 points with every paid order. Redeem 50 points for a meal.
          </p>
        </div>
        <div className="points-progress">
          <div className="progress-label">
            <span>Next meal</span>
            <strong>{profile.points % pointsPerMeal}/{pointsPerMeal} pts</strong>
          </div>
          <div
            aria-label={`${profile.points % pointsPerMeal} of ${pointsPerMeal} points toward next meal`}
            className="progress-track"
            role="progressbar"
            aria-valuemax={pointsPerMeal}
            aria-valuemin={0}
            aria-valuenow={profile.points % pointsPerMeal}
          >
            <span style={{ width: `${progress}%` }} />
          </div>
          <p>{pointsUntilMeal} more points until your next meal.</p>
          <Link className="button button-light" href="/cart">Redeem points</Link>
        </div>
      </section>

      <section className="order-history">
        <div className="section-heading">
          <div>
            <p className="eyebrow">PAST VISITS</p>
            <h2>Order history</h2>
          </div>
        </div>
        {profile.orders.length === 0 ? (
          <div className="empty-state">
            <h3>Your first order is waiting.</h3>
            <p>Place an order and you can keep track of it here.</p>
          </div>
        ) : (
          <div className="history-list">
            {profile.orders.map((order) => (
              <article className="history-order" key={order.id}>
                <div className="history-order-heading">
                  <div>
                    <p className="eyebrow">ORDER #{order.id}</p>
                    <h3>{new Date(order.createdAt).toLocaleDateString()}</h3>
                  </div>
                  <strong>{order.pointsSpent > 0 ? `${order.pointsSpent} pts` : `$${order.total.toFixed(2)}`}</strong>
                </div>
                <ul>
                  {order.items.map((item, index) => (
                    <li key={`${order.id}-${index}`}>
                      <span>{item.quantity} × {item.name}</span>
                      <span>{order.pointsSpent > 0 ? "Rewards meal" : `$${(item.unitPrice * item.quantity).toFixed(2)}`}</span>
                    </li>
                  ))}
                </ul>
                <p className="history-points">
                  {order.pointsEarned > 0
                    ? `+${order.pointsEarned} points earned`
                    : `${order.pointsSpent} points redeemed`}
                </p>
              </article>
            ))}
          </div>
        )}
      </section>
    </main>
  );
}
