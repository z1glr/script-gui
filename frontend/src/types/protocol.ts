/**
 * Script GUI protocol v1.0 (grouped describe inputs)
 * Types matching describe.schema.json, run-input.schema.json,
 * and run-result.schema.json.
 *
 * These types provide compile-time help, not runtime validation.
 * Use the original JSON Schemas to validate data from external programs.
 */

/** A JSON primitive accepted as an input value. */
export type RunInputValue = string | number | boolean;

/** JSON accepted on stdin by the script's `run` command.
 * Field names and actual types depend on the script's `describe` result.
 */
export type RunInput = Record<string, RunInputValue>;

/** Shared fields for every input definition. */
export interface BaseInput {
  /** Must match /^[A-Za-z][A-Za-z0-9_]*$/ (enforced at runtime). */
  id: string;
  label: string;
  description?: string;
}

export interface FloatInput extends BaseInput {
  type: "float";
  default?: number;
  min?: number;
  max?: number;
  /** Must be greater than zero. */
  step?: number;
  unit?: string;
}

export interface IntInput extends BaseInput {
  type: "int";
  /** All number-valued fields must be integers; validate at runtime. */
  default?: number;
  min?: number;
  max?: number;
  step?: number;
  unit?: string;
}

export interface StringInput extends BaseInput {
  type: "string";
  default?: string;
  minLength?: number;
  maxLength?: number;
  /** Regular-expression source string. */
  pattern?: string;
  multiline?: boolean;
  placeholder?: string;
}

export interface BoolInput extends BaseInput {
  type: "bool";
  default?: boolean;
}

export interface SelectOption {
  value: string | number;
  label: string;
}

export interface SelectInput extends BaseInput {
  type: "select";
  default?: string | number;
  options: [SelectOption, ...SelectOption[]];
}

export interface FileInput extends BaseInput {
  type: "file";
  default?: string;
  mode?: "open" | "save";
  /** Extensions such as '.csv' or '.txt'. */
  extensions?: string[];
}

export interface DirectoryInput extends BaseInput {
  type: "directory";
  default?: string;
  mode?: "open" | "save";
  /** Directory inputs cannot declare extensions. */
  extensions?: never;
}

/** Discriminated union: switch(input.type) narrows automatically in Vue/TS. */
export type InputDefinition =
  | FloatInput
  | IntInput
  | StringInput
  | BoolInput
  | SelectInput
  | FileInput
  | DirectoryInput;

/** Named group. Group position, and each input's position, define GUI order. */
export interface InputGroup {
  name: string;
  inputs: InputDefinition[];
}

/** JSON printed by `script describe`. */
export interface DescribeResult {
  protocolVersion: "1.0";
  name: string;
  description?: string;
  groups: InputGroup[];
}

/** Shared fields for every result item. */
export interface BaseResult {
  /** Must match /^[A-Za-z][A-Za-z0-9_]*$/ (enforced at runtime). */
  id: string;
  label: string;
  description?: string;
}

export interface NumberResult extends BaseResult {
  type: "number";
  value: number;
  unit?: string;
}

export interface TextResult extends BaseResult {
  type: "text";
  value: string;
}

export interface BoolResult extends BaseResult {
  type: "bool";
  value: boolean;
}

export interface TableColumn {
  id: string;
  label: string;
  unit?: string;
}

/** Each row is keyed by column id. Row cells may also contain null. */
export type TableRow = Record<string, string | number | boolean | null>;

export interface TableResult extends BaseResult {
  type: "table";
  value: {
    columns: [TableColumn, ...TableColumn[]];
    rows: TableRow[];
  };
}

/** Discriminated union: switch(result.type) narrows automatically. */
export type ResultItem = NumberResult | TextResult | BoolResult | TableResult;

/** JSON printed by `script run` on successful completion. */
export interface RunResult {
  results: ResultItem[];
}
