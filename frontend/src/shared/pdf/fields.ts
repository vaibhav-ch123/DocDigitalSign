export const fieldTypes = [
  "signature",
  "initials",
  "name",
  "date",
  "email",
  "text",
  "checkbox",
] as const;
export type FieldType = (typeof fieldTypes)[number];
export type Field = {
  type: FieldType;
  page: number;
  required: boolean;
  x: number;
  y: number;
  width: number;
  height: number;
};
export type Recipient = { name: string; email: string; fields: Field[] };
