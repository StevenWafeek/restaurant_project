"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useSyncExternalStore,
} from "react";
import type { Menu } from "@/lib/api";

export interface CartItem {
  menu: Menu;
  quantity: number;
}

interface CartContextValue {
  items: CartItem[];
  itemCount: number;
  addItem: (menu: Menu) => void;
  setQuantity: (menuId: number, quantity: number) => void;
  removeItem: (menuId: number) => void;
  clearCart: () => void;
}

const CartContext = createContext<CartContextValue | null>(null);
const emptyCart = "[]";
const cartStorageKey = "restaurant-cart";

function getSnapshot() {
  if (typeof window === "undefined") return emptyCart;
  return window.localStorage.getItem(cartStorageKey) ?? emptyCart;
}

function getServerSnapshot() {
  return emptyCart;
}

function subscribe(onChange: () => void) {
  window.addEventListener("storage", onChange);
  window.addEventListener("restaurant-cart-change", onChange);
  return () => {
    window.removeEventListener("storage", onChange);
    window.removeEventListener("restaurant-cart-change", onChange);
  };
}

function saveCart(items: CartItem[]) {
  window.localStorage.setItem(cartStorageKey, JSON.stringify(items));
  window.dispatchEvent(new Event("restaurant-cart-change"));
}

export function CartProvider({ children }: { children: React.ReactNode }) {
  const snapshot = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
  const items = useMemo(() => JSON.parse(snapshot) as CartItem[], [snapshot]);

  const addItem = useCallback((menu: Menu) => {
    const current = JSON.parse(getSnapshot()) as CartItem[];
    const existing = current.find((item) => item.menu.id === menu.id);
    saveCart(
      existing
        ? current.map((item) =>
            item.menu.id === menu.id
              ? { ...item, menu, quantity: item.quantity + 1 }
              : item,
          )
        : [...current, { menu, quantity: 1 }],
    );
  }, []);

  const setQuantity = useCallback((menuId: number, quantity: number) => {
    const current = JSON.parse(getSnapshot()) as CartItem[];
    saveCart(
      quantity < 1
        ? current.filter((item) => item.menu.id !== menuId)
        : current.map((item) =>
            item.menu.id === menuId ? { ...item, quantity } : item,
          ),
    );
  }, []);

  const removeItem = useCallback((menuId: number) => {
    const current = JSON.parse(getSnapshot()) as CartItem[];
    saveCart(current.filter((item) => item.menu.id !== menuId));
  }, []);

  const clearCart = useCallback(() => saveCart([]), []);
  const itemCount = items.reduce((total, item) => total + item.quantity, 0);

  const value = useMemo(
    () => ({ items, itemCount, addItem, setQuantity, removeItem, clearCart }),
    [items, itemCount, addItem, setQuantity, removeItem, clearCart],
  );

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>;
}

export function useCart() {
  const context = useContext(CartContext);
  if (!context) {
    throw new Error("useCart must be used within CartProvider.");
  }
  return context;
}
