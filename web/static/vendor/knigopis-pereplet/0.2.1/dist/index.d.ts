import { type Style } from './cover.ts';
export interface Book {
    title: string;
    author?: string;
}
export interface Options {
    style?: string;
    variant?: number;
    age?: number;
    id?: string;
}
export interface Cover {
    svg: string;
    style: string;
    variant: string;
    fonts: string[];
}
export declare const STYLES: readonly Pick<Style, 'id' | 'name' | 'variants'>[];
export declare function drawCover(book: Book, opts?: Options): Cover;
