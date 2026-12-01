import { AuthForm } from "@/components/auth-form";

export default function SignupPage() {
  return (
    <main className="auth-page">
      <AuthForm audience="user" mode="signup" />
    </main>
  );
}
