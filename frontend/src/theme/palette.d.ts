type Scale = Record<"50" | "100" | "200" | "300" | "400" | "500" | "600" | "700" | "800" | "900" | "950", string>;

declare const palette: {
  white: string;
  slate: Scale;
  indigo: Scale;
  emerald: Scale;
  rose: Scale;
};

export = palette;
