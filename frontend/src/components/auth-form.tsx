"use client";

import Link from "next/link";
import { FormEvent, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";
import { apiRequest, type UserRole } from "@/lib/api";

interface AuthFormProps {
  mode: "login" | "signup";
  audience: "user" | "admin";
}

export function AuthForm({ mode, audience }: AuthFormProps) {
  const router = useRouter();
  const { signIn, signOut } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [inviteCode, setInviteCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const isAdmin = audience === "admin";
  const isSignup = mode === "signup";

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setBusy(true);

    try {
      if (isSignup) {
        await apiRequest<{ message: string }>(
          isAdmin ? "/admin/signup" : "/signup",
          {
            method: "POST",
            body: JSON.stringify(
              isAdmin
                ? { email, password, inviteCode }
                : { email, password },
            ),
          },
        );
        router.push(isAdmin ? "/admin/login?created=1" : "/login?created=1");
        return;
      }

      const role: UserRole = await signIn(email, password);
      if (isAdmin && role !== "admin") {
        signOut();
        throw new Error("This account does not have admin access.");
      }
      if (!isAdmin && role === "admin") {
        router.push("/admin/dashboard");
        return;
      }
      router.push("/");
    } catch (submitError) {
      setError(
        submitError instanceof Error
          ? submitError.message
          : "Something went wrong. Please try again.",
      );
    } finally {
      setBusy(false);
    }
  }

  const title = isSignup
    ? isAdmin
      ? "Create an admin account"
      : "Make yourself at home"
    : isAdmin
      ? "Admin sign in"
      : "Welcome back";

  return (
    <section className="auth-card">
      <p className="eyebrow">{isAdmin ? "STAFF ACCESS" : "OLIVE & EMBER"}</p>
      <h1>{title}</h1>
      <p className="muted">
        {isSignup
          ? isAdmin
            ? "Admin registration requires an invitation from the restaurant."
            : "Create an account to stay connected with us."
          : isAdmin
            ? "Sign in with your restaurant administrator account."
            : "Sign in to your account."}
      </p>
      <form className="form-stack" onSubmit={handleSubmit}>
        <label>
          Email address
          <input
            autoComplete="email"
            onChange={(event) => setEmail(event.target.value)}
            required
            type="email"
            value={email}
          />
        </label>
        <label>
          Password
          <input
            autoComplete={isSignup ? "new-password" : "current-password"}
            minLength={6}
            onChange={(event) => setPassword(event.target.value)}
            required
            type="password"
            value={password}
          />
        </label>
        {isAdmin && isSignup && (
          <label>
            Invitation code
            <input
              autoComplete="off"
              onChange={(event) => setInviteCode(event.target.value)}
              required
              type="password"
              value={inviteCode}
            />
          </label>
        )}
        {error && (
          <p className="form-error" role="alert">
            {error}
          </p>
        )}
        <button className="button button-primary full-width" disabled={busy}>
          {busy
            ? "Please wait..."
            : isSignup
              ? "Create account"
              : "Sign in"}
        </button>
      </form>
      <p className="form-footnote">
        {isAdmin ? (
          isSignup ? (
            <>
              Already have access? <Link href="/admin/login">Admin sign in</Link>
            </>
          ) : (
            <>
              Need an invitation? <Link href="/admin/signup">Create admin account</Link>
            </>
          )
        ) : isSignup ? (
          <>
            Already a member? <Link href="/login">Sign in</Link>
          </>
        ) : (
          <>
            New here? <Link href="/signup">Create an account</Link>
          </>
        )}
      </p>
    </section>
  );
}
