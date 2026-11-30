"use client";

import Link from "next/link";
import Image from "next/image";
import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";
import { apiRequest, type Menu, type MenuInput } from "@/lib/api";

const emptyForm: MenuInput = {
  name: "",
  price: 0,
  category: "",
  availability: true,
  discountPercent: null,
  imageUrl: "",
};

export default function AdminDashboardPage() {
  const router = useRouter();
  const { ready, role, token } = useAuth();
  const [menus, setMenus] = useState<Menu[]>([]);
  const [form, setForm] = useState<MenuInput>(emptyForm);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [imageFile, setImageFile] = useState<File | null>(null);
  const imageInput = useRef<HTMLInputElement>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const loadMenus = useCallback(async () => {
    if (!token) return;
    const result = await apiRequest<Menu[] | null>("/menus", {}, token);
    setMenus(result ?? []);
  }, [token]);

  useEffect(() => {
    if (ready && role !== "admin") {
      router.replace("/admin/login");
    }
  }, [ready, role, router]);

  useEffect(() => {
    if (!ready || role !== "admin" || !token) return;
    let active = true;
    apiRequest<Menu[] | null>("/menus", {}, token)
      .then((result) => {
        if (active) setMenus(result ?? []);
      })
      .catch((loadError: unknown) => {
        if (active) {
          setError(
            loadError instanceof Error
              ? loadError.message
              : "Could not load the menu.",
          );
        }
      });
    return () => {
      active = false;
    };
  }, [ready, role, token]);

  function startEditing(menu: Menu) {
    setEditingId(menu.id);
    setForm({
      name: menu.name,
      price: menu.price,
      category: menu.category,
      availability: menu.availability,
      discountPercent: menu.discountPercent,
      imageUrl: menu.imageUrl,
    });
    setImageFile(null);
    if (imageInput.current) imageInput.current.value = "";
    setError("");
  }

  function resetForm() {
    setEditingId(null);
    setForm(emptyForm);
    setImageFile(null);
    if (imageInput.current) imageInput.current.value = "";
  }

  async function saveMenu(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token) return;
    setBusy(true);
    setError("");
    try {
      const menuInput = { ...form };
      if (imageFile) {
        const imageData = new FormData();
        imageData.append("image", imageFile);
        const uploaded = await apiRequest<{ imageUrl: string }>(
          "/uploads",
          { method: "POST", body: imageData },
          token,
        );
        menuInput.imageUrl = uploaded.imageUrl;
      }
      await apiRequest<Menu>(
        editingId ? `/menus/${editingId}` : "/menus",
        {
          method: editingId ? "PUT" : "POST",
          body: JSON.stringify(menuInput),
        },
        token,
      );
      await loadMenus();
      resetForm();
    } catch (saveError) {
      setError(
        saveError instanceof Error
          ? saveError.message
          : "Could not save this menu item.",
      );
    } finally {
      setBusy(false);
    }
  }

  async function deleteMenu(id: number) {
    if (!token || !window.confirm("Delete this menu item?")) return;
    setError("");
    try {
      await apiRequest<{ message: string }>(
        `/menus/${id}`,
        { method: "DELETE" },
        token,
      );
      setMenus((current) => current.filter((menu) => menu.id !== id));
      if (editingId === id) resetForm();
    } catch (deleteError) {
      setError(
        deleteError instanceof Error
          ? deleteError.message
          : "Could not delete this menu item.",
      );
    }
  }

  if (!ready || role !== "admin") {
    return (
      <main className="content-page">
        <p className="muted">Checking administrator access...</p>
      </main>
    );
  }

  return (
    <main className="content-page admin-page">
      <div className="page-heading">
        <div>
          <p className="eyebrow">RESTAURANT OPERATIONS</p>
          <h1>Menu dashboard</h1>
          <p className="muted">
            Add dishes, keep availability up to date, and manage your menu.
          </p>
        </div>
        <Link className="text-link" href="/">
          View public menu →
        </Link>
      </div>

      {error && (
        <p className="notice notice-error" role="alert">
          {error}
        </p>
      )}

      <div className="admin-layout">
        <section className="panel">
          <div className="panel-heading">
            <div>
              <p className="eyebrow">{editingId ? "EDIT DISH" : "NEW DISH"}</p>
              <h2>{editingId ? "Update menu item" : "Add to the menu"}</h2>
            </div>
          </div>
          <form className="form-stack" onSubmit={saveMenu}>
            <label>
              Dish name
              <input
                onChange={(event) =>
                  setForm((current) => ({ ...current, name: event.target.value }))
                }
                required
                value={form.name}
              />
            </label>
            <div className="form-row">
              <label>
                Price
                <input
                  min="0"
                  onChange={(event) =>
                    setForm((current) => ({
                      ...current,
                      price: Number(event.target.value),
                    }))
                  }
                  required
                  step="0.01"
                  type="number"
                  value={form.price || ""}
                />
              </label>
              <label>
                Category
                <input
                  onChange={(event) =>
                    setForm((current) => ({
                      ...current,
                      category: event.target.value,
                    }))
                  }
                  required
                  value={form.category}
                />
              </label>
            </div>
            <label>
              Discount (%)
              <input
                max="100"
                min="0"
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    discountPercent:
                      event.target.value === ""
                        ? null
                        : Number(event.target.value),
                  }))
                }
                placeholder="No discount"
                step="0.1"
                type="number"
                value={form.discountPercent ?? ""}
              />
            </label>
            <label>
              Dish photo
              <input
                accept="image/jpeg,image/png,image/webp,image/gif"
                onChange={(event) =>
                  setImageFile(event.target.files?.[0] ?? null)
                }
                ref={imageInput}
                type="file"
              />
              <span className="input-hint">
                Optional · JPEG, PNG, WebP, or GIF · up to 5 MB
              </span>
              {imageFile && (
                <span className="input-hint">Selected: {imageFile.name}</span>
              )}
              {!imageFile && form.imageUrl && (
                <Image
                  alt={`Current photo of ${form.name}`}
                  className="admin-image-preview"
                  height={150}
                  src={`${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:3000"}${form.imageUrl}`}
                  unoptimized
                  width={300}
                />
              )}
            </label>
            <label className="checkbox-label">
              <input
                checked={form.availability}
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    availability: event.target.checked,
                  }))
                }
                type="checkbox"
              />
              Available to order
            </label>
            <div className="button-row">
              <button className="button button-primary" disabled={busy}>
                {busy ? "Saving..." : editingId ? "Save changes" : "Add dish"}
              </button>
              {editingId && (
                <button
                  className="button button-secondary"
                  onClick={resetForm}
                  type="button"
                >
                  Cancel
                </button>
              )}
            </div>
          </form>
        </section>

        <section className="panel menu-admin-panel">
          <div className="panel-heading">
            <div>
              <p className="eyebrow">CURRENT MENU</p>
              <h2>{menus.length} {menus.length === 1 ? "dish" : "dishes"}</h2>
            </div>
          </div>
          {menus.length === 0 ? (
            <p className="empty-state">No menu items yet. Add your first dish.</p>
          ) : (
            <div className="admin-menu-list">
              {menus.map((menu) => (
                <article className="admin-menu-item" key={menu.id}>
                  {menu.imageUrl ? (
                    <Image
                      alt=""
                      className="admin-menu-thumb"
                      height={58}
                      src={`${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:3000"}${menu.imageUrl}`}
                      unoptimized
                      width={58}
                    />
                  ) : (
                    <div className="admin-menu-thumb admin-menu-thumb-empty" aria-hidden="true">
                      {menu.name.slice(0, 1).toUpperCase()}
                    </div>
                  )}
                  <div className="menu-item-copy">
                    <h3>{menu.name}</h3>
                    <p>
                      {menu.category} · ${menu.price.toFixed(2)} ·{" "}
                      {menu.availability ? "Available" : "Unavailable"}
                      {menu.discountPercent ? ` · ${menu.discountPercent}% off` : ""}
                    </p>
                  </div>
                  <div className="button-row compact-actions">
                    <button
                      className="button button-small button-secondary"
                      onClick={() => startEditing(menu)}
                      type="button"
                    >
                      Edit
                    </button>
                    <button
                      className="button button-small button-danger"
                      onClick={() => void deleteMenu(menu.id)}
                      type="button"
                    >
                      Delete
                    </button>
                  </div>
                </article>
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
