// src/types/stats.ts
export interface Process {
  pid: number;
  name: string;
  memory: number;
  percent: number;
}

export type Swap = {
  used: number;
  total: number;
};

export type Memory = {
  total: number;
  used: number;
  percent: number;
  cached: number;
  swap: Swap | null;
};
