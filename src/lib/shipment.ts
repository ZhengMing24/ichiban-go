import type { ShipmentStatus } from "./api";

export const SHIPMENT_STEPS: ShipmentStatus[] = ["pending", "processing", "shipped", "delivered"];

const STATUS_VISUALS: Record<ShipmentStatus, { label: string; className: string }> = {
  pending: { label: "待處理", className: "text-amber-600" },
  processing: { label: "備貨中", className: "text-sky-600" },
  shipped: { label: "已出貨", className: "text-emerald-600" },
  delivered: { label: "已送達", className: "text-gray-500" },
};

export function getShipmentStatusVisual(status: ShipmentStatus) {
  return STATUS_VISUALS[status] ?? STATUS_VISUALS.pending;
}
