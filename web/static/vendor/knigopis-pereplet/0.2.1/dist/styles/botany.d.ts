import { type Rng } from '../core.ts';
import { type Style } from '../cover.ts';
export declare function blade(x: number, y: number, l: number, w: number, a: number): string;
export declare function leaf(r: Rng, x: number, y: number, l: number, a: number, kind?: number): [string, string];
export declare const sprig: (s: number) => string;
export declare function fern(x: number, y: number, l: number, a: number, bend: number, k?: number): [string, string];
export declare const botany: Style;
