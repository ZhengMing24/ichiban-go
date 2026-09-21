import { useEffect, useState } from "react";
import { toProduct } from "../data/mockData";
import * as api from "../lib/api";
import type { Product } from "../types";

export function useProducts() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    api
      .fetchProducts()
      .then((list) => {
        if (!cancelled) setProducts(list.map(toProduct));
      })
      .catch(() => {})
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return { products, loading };
}
