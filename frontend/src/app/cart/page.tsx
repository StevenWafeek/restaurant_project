"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";
import { useCart } from "@/components/cart-provider";
import { apiRequest } from "@/lib/api";

const pointsPerMeal = 50;

interface OrderResult {
  id: number;
  total: number;
  pointsEarned: number;
  pointsSpent: number;
  pointsBalance?: number;
}

function priceFor(menu: { price: number; discountPercent: number | null }) {
  return menu.discountPercent != null && menu.discountPercent > 0
    ? menu.price * (1 - menu.discountPercent / 100)
    : menu.price;
}

export default function CartPage() {
  const router = useRouter();
  const { role, token, ready } = useAuth();
  const { items, setQuantity, removeItem, clearCart } = useCart();
  const [paymentMethod, setPaymentMethod] = useState<"cash" | "points">("cash");
  const [accountPoints, setAccountPoints] = useState<{
    token: string;
    points: number;
  } | null>(null);
  const points = accountPoints?.token === token ? accountPoints.points : null;
  const checkoutPaymentMethod = role === "user" ? paymentMethod : "cash";
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [receipt, setReceipt] = useState<OrderResult | null>(null);

  useEffect(() => {
    if (ready && role === "admin") router.replace("/admin/dashboard");
  }, [ready, role, router]);

  useEffect(() => {
    if (role !== "user" || !token) return;
    let active = true;
    apiRequest<{ points: number }>("/profile", {}, token)
      .then((profile) => {
        if (active) setAccountPoints({ token, points: profile.points });
      })
      .catch((profileError: unknown) => {
        if (active) {
          setError(
            profileError instanceof Error
              ? profileError.message
              : "Could not load your points balance.",
          );
        }
      });
    return () => {
      active = false;
    };
  }, [role, token]);

  useEffect(() => {
    function clearPreviousReceipt() {
      setReceipt(null);
    }

    window.addEventListener("restaurant-cart-change", clearPreviousReceipt);
    return () =>
      window.removeEventListener("restaurant-cart-change", clearPreviousReceipt);
  }, []);

  const total = items.reduce(
    (sum, item) => sum + priceFor(item.menu) * item.quantity,
    0,
  );
  const pointsRequired = items.reduce(
    (sum, item) => sum + item.quantity * pointsPerMeal,
    0,
  );

  async function checkout() {
    if (role === "admin" || (role === "user" && !token)) return;
    setBusy(true);
    setError("");
    try {
      const result = await apiRequest<OrderResult>(
        role === "user" ? "/orders" : "/guest-orders",
        {
          method: "POST",
          body: JSON.stringify({
            paymentMethod: checkoutPaymentMethod,
            items: items.map((item) => ({
              menuId: item.menu.id,
              quantity: item.quantity,
            })),
          }),
        },
        role === "user" ? token ?? undefined : undefined,
      );
      clearCart();
      setReceipt(result);
      if (role === "user" && token && result.pointsBalance != null) {
        setAccountPoints({ token, points: result.pointsBalance });
      }
    } catch (checkoutError) {
      setError(
        checkoutError instanceof Error
          ? checkoutError.message
          : "Could not complete your order.",
      );
    } finally {
      setBusy(false);
    }
  }

  if (!ready || role === "admin") {
    return <main className="content-page"><p className="muted">Loading your bag...</p></main>;
  }

  if (receipt && items.length === 0) {
    return (
      <main className="content-page">
        <section className="empty-state order-success" role="status">
          <p className="eyebrow">ORDER #{receipt.id}</p>
          <h1>Your order is in.</h1>
          <p>
            {receipt.pointsEarned > 0
              ? `You earned ${receipt.pointsEarned} points.`
              : receipt.pointsSpent > 0
                ? `${receipt.pointsSpent} points were used for your meal.`
                : "Guest checkout complete. No profile or points were used."}
          </p>
          {receipt.pointsBalance != null && (
            <p className="muted">Your balance is now {receipt.pointsBalance} points.</p>
          )}
          <div className="button-row centered-actions">
            {role === "user" && <Link className="button button-primary" href="/profile">View my account</Link>}
            <Link className="button button-secondary" href="/">Back to menu</Link>
          </div>
        </section>
      </main>
    );
  }

  return (
    <main className="content-page cart-page">
      <div className="page-heading">
        <div>
          <p className="eyebrow">YOUR SELECTION</p>
          <h1>Shopping bag</h1>
          <p className="muted">A good meal is just around the corner.</p>
        </div>
        <Link className="text-link" href="/">Continue browsing →</Link>
      </div>

      {error && <p className="notice notice-error" role="alert">{error}</p>}

      {items.length === 0 ? (
        <div className="empty-state">
          <h3>Your bag is taking a little break.</h3>
          <p>Add a dish from our menu and it will be waiting here.</p>
          <Link className="button button-primary empty-cart-action" href="/">Explore the menu</Link>
        </div>
      ) : (
        <div className="cart-layout">
          <section className="panel cart-items" aria-label="Items in your bag">
            {items.map(({ menu, quantity }) => (
              <article className="cart-item" key={menu.id}>
                <div className="cart-item-mark" aria-hidden="true">
                  {menu.name.slice(0, 1).toUpperCase()}
                </div>
                <div className="cart-item-copy">
                  <p className="dish-category">{menu.category}</p>
                  <h2>{menu.name}</h2>
                  <p>${priceFor(menu).toFixed(2)} each</p>
                </div>
                <label className="quantity-control">
                  <span className="visually-hidden">Quantity for {menu.name}</span>
                  <input
                    max="20"
                    min="1"
                    onChange={(event) => {
                      const next = Number(event.target.value);
                      if (next >= 1 && next <= 20) setQuantity(menu.id, next);
                    }}
                    type="number"
                    value={quantity}
                  />
                </label>
                <strong className="cart-line-total">
                  ${(priceFor(menu) * quantity).toFixed(2)}
                </strong>
                <button
                  aria-label={`Remove ${menu.name}`}
                  className="remove-item"
                  onClick={() => removeItem(menu.id)}
                  type="button"
                >
                  Remove
                </button>
              </article>
            ))}
          </section>

          <aside className="panel order-summary">
            <p className="eyebrow">CHECKOUT</p>
            <h2>Order summary</h2>
            <div className="summary-row">
              <span>{items.reduce((sum, item) => sum + item.quantity, 0)} meals</span>
              <strong>${total.toFixed(2)}</strong>
            </div>
            <div className="payment-choice">
              <p>How would you like to pay?</p>
              <label>
                <input
                  checked={paymentMethod === "cash"}
                  onChange={() => setPaymentMethod("cash")}
                  name="payment"
                  type="radio"
                />
                Pay for this order
              </label>
              {role === "user" && (
                <label className={points === null ? "choice-disabled" : ""}>
                  <input
                    checked={paymentMethod === "points"}
                    disabled={points === null}
                    onChange={() => setPaymentMethod("points")}
                    name="payment"
                    type="radio"
                  />
                  Redeem {pointsRequired} points ({pointsPerMeal} per meal)
                </label>
              )}
            </div>
            {role === "user" && (
              <p className="points-note">
                {points == null ? "Loading your points balance..." : `Your balance: ${points} points.`}
              </p>
            )}
            {checkoutPaymentMethod === "points" ? (
              <p className="summary-total">Points due <strong>{pointsRequired} pts</strong></p>
            ) : (
              <p className="summary-total">Total <strong>${total.toFixed(2)}</strong></p>
            )}
            {!role && <p className="points-note">Ordering as a guest? No account or points needed.</p>}
            <button
              className="button button-primary full-width"
              disabled={
                busy ||
                (checkoutPaymentMethod === "points" &&
                  (points === null || points < pointsRequired))
              }
              onClick={() => void checkout()}
              type="button"
            >
              {busy
                ? "Placing order..."
                : checkoutPaymentMethod === "points"
                  ? "Redeem meals"
                  : "Place order"}
            </button>
            {role === "user" && <Link className="summary-account-link" href="/profile">Check my points balance →</Link>}
          </aside>
        </div>
      )}
    </main>
  );
}
