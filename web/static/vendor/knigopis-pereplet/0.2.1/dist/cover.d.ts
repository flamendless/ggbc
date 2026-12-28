import { type Rng } from './core.ts';
import { type Font } from './text.ts';
export interface Ctx {
    title: string;
    author: string;
    r: Rng;
    v: number;
    id: string;
    s: number;
    L: number;
    R: number;
    cx: number;
    cw: number;
}
export interface Art {
    svg: string;
    tex?: 'cloth' | 'leather' | 'grain' | 'none';
    spine?: 'cloth' | 'leather';
    sc?: string;
    corners?: boolean;
    frame?: string;
    age?: number;
    base?: string;
}
export interface Style {
    id: string;
    name: string;
    variants: string[];
    w?: number;
    sp?: number;
    draw: (c: Ctx) => Art;
}
export declare const rect: (x: number, y: number, w: number, h: number, fill: string, extra?: string) => string;
export declare const bg: (fill: string) => string;
export declare const circle: (x: number, y: number, r: number, fill: string, extra?: string) => string;
export declare const path: (d: string, fill: string, extra?: string) => string;
export declare const stroke: (d: string, color: string, sw: number, extra?: string) => string;
export declare const frame: (x: number, y: number, w: number, h: number, color: string, sw: number, extra?: string) => string;
export declare const pattern: (id: string, w: number, h: number, body: string, extra?: string) => string;
export declare const g: (body: string, attrs: string) => string;
export declare const clip: (id: string, d: string, body: string) => string;
export declare const sk: (c: string, w: number) => string;
export declare const op: (o: number) => string;
export declare const grad: (id: string, a: string, b: string, x2?: number, y2?: number) => string;
export interface Box {
    x: number;
    y: number;
    w: number;
    h: number;
}
export interface TextOpts {
    font: Font;
    max: number;
    min?: number;
    lines?: number;
    lh?: number;
    color: string;
    align?: 'start' | 'middle' | 'end';
    af?: Font;
    as?: number;
    ac?: string;
    at?: 'top' | 'center' | 'bottom' | 'split' | 'splitUp';
    authorFirst?: boolean;
    gap?: number;
    mid?: (y: number, x: number) => string;
    halo?: string;
}
export declare const AUTHOR: Font;
export declare function texts(c: Ctx, b: Box, o: TextOpts): string;
export declare const initial: (s: string) => string;
export declare function texture(id: string, kind: string, w?: number): string;
export declare const hinge: (s: number) => string;
export declare function lab(k: number, x: number, y: number, w: number, h: number): string;
export declare function box(k: number, x: number, y: number, w: number, h: number, col: string): string;
export declare function orns(k: number, x: number, y: number, w: number, h: number, col: string): string;
export declare const SPINE = 12;
export declare function dress(c: Ctx, a: Art): string;
export declare function wear(c: Ctx, a: number, base: string): string;
export declare const GOLD = "#d6b46e";
export declare const PAPER: string[];
export declare const paper: (r: Rng) => string;
