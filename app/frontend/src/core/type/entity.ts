export type PaymentMethod =
  | "cash"
  | "qris"
  | "transfer";

export type PaymentStatus =
  | "pending"
  | "paid"
  | "failed"
  | "canceled"
  | "refunded";

export type DeliveryMethod =
  | "pickup"
  | "delivery";

export type StockMovementType =
  | "purchase"
  | "sale"
  | "adjustment"
  | "return"
  | "initial";

export interface User {
  id: string;
  email: string;
  name: string;
  emailVerifiedAt?: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface Unit {
  id: number;
  name: string;
  symbol: string;
}

export interface Category {
  id: number;
  name: string;
  createdAt: string;
  updatedAt: string;
}

export interface Product {
  id: string;
  name: string;
  photo: string;
  stock: number;
  price: number;
  categoryId: number;
  category?: Category;
  units?: ProductUnit[];
  stocks?: ProductStock[];
  costPrice: number;
  sellPrice: number;
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
}

export interface ProductUnit {
  id: number;
  productId: string;
  product?: Product;
  unitId: number;
  unit?: Unit;
  isBase: boolean;
  conversionFactors: number;
  sellPrice: number;
  createdAt: string;
  updatedAt: string;
}

export interface ProductStock {
  id: number;
  productId: string;
  product?: Product;
  type: StockMovementType;
  quantity: number;
  stockBefore: number;
  stockAfter: number;
  notes: string;
  createdAt: string;
  updatedAt: string;
}

export interface Sale {
  id: string;
  invoiceNumber: string;
  saleDate: string;
  subtotal: number;
  discount: number;
  tax: number;
  total: number;
  paidAmount: number;
  changeAmount: number;
  paymentMethod: PaymentMethod;
  paymentStatus: PaymentStatus;
  notes: string;
  items?: SaleItem[];
  customerName: string;
  customerLocation: string;
  deliveryMethod: DeliveryMethod;
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
}

export interface SaleItem {
  id: number;
  saleId: string;
  sale?: Sale;
  productId: string;
  product?: Product;
  unitId: number;
  unit?: ProductUnit;
  unitQuantity: number;
  baseQuantity: number;
  unitPrice: number;
  subtotal: number;
}

export interface Purchase {
  id: string;
  purchaseDate: string;
  subtotal: number;
  discount: number;
  tax: number;
  total: number;
  notes: string;
  items?: PurchaseItem[];
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
}

export interface PurchaseItem {
  id: number;
  purchaseId: string;
  purchase?: Purchase;
  productId: string;
  product?: Product;
  unitId: number;
  unit?: ProductUnit;
  unitQuantity: number;
  baseQuantity: number;
  unitPrice: number;
  subtotal: number;
}
