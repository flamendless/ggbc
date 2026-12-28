export interface Font {
    key: string;
    weight: number;
    css: string;
    upper?: boolean;
    ls?: number;
}
export declare const F: {
    serif: Font;
    old: Font;
    didone: Font;
    antique: Font;
    narrow: Font;
    tech: Font;
    heavy: Font;
    slav: Font;
    mono: Font;
};
export declare const caps: (f: Font, ls?: number) => Font;
export declare const up: (s: string) => string;
export declare const used: Set<Font>;
export declare function measure(s: string, f: Font, size: number): number;
export interface Fit {
    lines: string[];
    size: number;
    font: Font;
    lh: number;
    maxW: number;
}
export interface FitOpts {
    maxW: number;
    lines?: number;
    max: number;
    min?: number;
    lh?: number;
}
export declare function fit(text: string, f: Font, o: FitOpts): Fit | null;
export declare const cap: (t: Fit | null) => number;
export declare const block: (t: Fit | null) => number;
export declare const height: (t: Fit | null) => number;
export declare function txt(t: Fit | null, x: number, y: number, fill: string, anchor?: string, extra?: string): string;
