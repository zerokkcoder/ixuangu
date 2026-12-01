import { create } from "zustand";

type SelectionState = {
  selectedCode: string;
  start: string;
  end: string;
  setSelectedCode: (code: string) => void;
  setRange: (start: string, end: string) => void;
};

export const useSelectionStore = create<SelectionState>((set) => ({
  selectedCode: "",
  start: "",
  end: "",
  setSelectedCode: (selectedCode) => set({ selectedCode }),
  setRange: (start, end) => set({ start, end }),
}));
