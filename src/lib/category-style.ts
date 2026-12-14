import type { CategoryStyle, TopicInfo } from '$generated/api';
import { ICONS } from '@solairefr/gosvelte-front/ui/icons.js';

export const DEFAULT_CATEGORY_ICON = 'tag';
export const DEFAULT_CATEGORY_COLOR = '#64748b';

export const CATEGORY_ICON_CHOICES: readonly string[] = [
	'sparkles',
	'code',
	'shield',
	'cloud',
	'globe',
	'database',
	'settings',
	'cpu',
	'chart',
	'flask',
	'terminal',
	'zap',
	'book',
	'lock',
	'star',
	'bell',
	'smartphone',
	'car',
	'gamepad',
	'radio',
	'leaf',
	'briefcase',
	'compass',
	'rocket',
	'layers',
	'wrench',
	'newspaper',
	'tag'
];

export const CATEGORY_COLOR_PRESETS: readonly string[] = [
	'#7c3aed',
	'#2563eb',
	'#dc2626',
	'#0284c7',
	'#0d9488',
	'#d97706',
	'#4f46e5',
	'#65a30d',
	'#059669',
	'#db2777',
	'#1d4ed8',
	'#eab308',
	'#9333ea',
	'#b91c1c',
	'#f59e0b',
	'#ea580c',
	'#0891b2',
	'#be123c',
	'#6d28d9',
	'#0f766e',
	'#16a34a',
	'#4338ca',
	'#0369a1',
	'#e11d48',
	'#7e22ce',
	'#b45309',
	'#334155',
	'#64748b'
];

export interface ResolvedCategoryStyle {
	icon: string;
	color: string;
	configured: boolean;
}

const EXTRA_CATEGORY_ICONS: Record<string, string> = {
	code: 'M16 18l6-6-6-6M8 6l-6 6 6 6',
	cloud: 'M18 10h-1.26A8 8 0 1 0 9 20h9a5 5 0 0 0 0-10z',
	cpu: 'M4 4h16v16H4zM9 9h6v6H9zM9 1v3M15 1v3M9 20v3M15 20v3M20 9h3M20 14h3M1 9h3M1 14h3',
	flask: 'M9 3h6M10 3v5.6L4.5 19a2 2 0 0 0 1.7 3h11.6a2 2 0 0 0 1.7-3L14 8.6V3',
	tag: 'M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82zM7 7h.01',
	terminal: 'M4 17l6-6-6-6M12 19h8',
	zap: 'M13 2 3 14h9l-1 8 10-12h-9z',
	book: 'M4 19.5A2.5 2.5 0 0 1 6.5 17H20M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z',
	smartphone: 'M7 2h10a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2zM12 18h.01',
	car: 'M5 17h14v-5l-2-5H7L5 12v5zM5 17a2 2 0 1 0 4 0M15 17a2 2 0 1 0 4 0M5 12h14',
	gamepad: 'M6 11h4M8 9v4M15 12h.01M18 10h.01M5 7h14a3 3 0 0 1 3 5l-1 5a2 2 0 0 1-3.4 1L15 16H9l-2.6 2A2 2 0 0 1 3 17l-1-5a3 3 0 0 1 3-5z',
	radio: 'M4.9 19.1C1 15.2 1 8.8 4.9 4.9M7.8 16.2a6 6 0 0 1 0-8.4M16.2 7.8a6 6 0 0 1 0 8.4M19.1 4.9C23 8.8 23 15.2 19.1 19.1M12 12h.01',
	leaf: 'M11 20A7 7 0 0 1 9.8 6.1C15.5 5 17 4.48 19 2c1 2 2 4.18 2 8 0 5.5-4.78 10-10 10zM2 21c0-3 1.85-5.36 5.08-6C9.5 14.52 12 13 13 12',
	briefcase: 'M20 7H4a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2zM16 7V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v2',
	compass: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20zM16.24 7.76l-2.12 6.36-6.36 2.12 2.12-6.36z',
	rocket: 'M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09zM12 15l-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z',
	layers: 'm12 2 10 5-10 5-10-5 10-5zM2 12l10 5 10-5M2 17l10 5 10-5',
	wrench: 'M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z',
	newspaper: 'M4 22h16a2 2 0 0 0 2-2V4a2 2 0 0 0-2-2H8a2 2 0 0 0-2 2v16a2 2 0 0 1-2 2zm0 0a2 2 0 0 1-2-2v-9c0-1.1.9-2 2-2h2M10 6h8M10 10h8M10 14h4'
};

export function registerCategoryIcons(): void {
	Object.assign(ICONS, EXTRA_CATEGORY_ICONS);
}

registerCategoryIcons();

function hashLabel(value: string): number {
	let hash = 2166136261;
	for (let i = 0; i < value.length; i++) {
		hash ^= value.charCodeAt(i);
		hash = Math.imul(hash, 16777619);
	}
	return hash >>> 0;
}

function pickFromPalette(palette: readonly string[], used: Set<string>, seed: number): string {
	const start = seed % palette.length;
	for (let offset = 0; offset < palette.length; offset++) {
		const candidate = palette[(start + offset) % palette.length];
		if (!used.has(candidate)) {
			return candidate;
		}
	}
	return palette[start];
}

export function buildCategoryStyleMap(
	styles: readonly CategoryStyle[],
	extraCategories: readonly string[] = []
): Map<string, ResolvedCategoryStyle> {
	const map = new Map<string, ResolvedCategoryStyle>();
	const usedIcons = new Set<string>();
	const usedColors = new Set<string>();

	for (const style of styles) {
		const icon = style.icon || DEFAULT_CATEGORY_ICON;
		const color = (style.color || DEFAULT_CATEGORY_COLOR).toLowerCase();
		map.set(style.label.toLowerCase(), { icon, color, configured: true });
		usedIcons.add(icon);
		usedColors.add(color);
	}

	const unseenNames = [...new Set(extraCategories.map((name) => name.trim()).filter(Boolean))].sort((a, b) =>
		a.localeCompare(b)
	);
	for (const name of unseenNames) {
		const key = name.toLowerCase();
		if (map.has(key)) {
			continue;
		}
		const seed = hashLabel(key);
		const icon = pickFromPalette(CATEGORY_ICON_CHOICES, usedIcons, seed);
		const color = pickFromPalette(CATEGORY_COLOR_PRESETS, usedColors, seed);
		usedIcons.add(icon);
		usedColors.add(color);
		map.set(key, { icon, color, configured: true });
	}

	return map;
}

export function resolveCategoryStyle(
	category: string,
	styleMap?: ReadonlyMap<string, ResolvedCategoryStyle>
): ResolvedCategoryStyle {
	const key = category.trim().toLowerCase();
	const found = styleMap?.get(key);
	if (found) {
		return found;
	}
	if (!key) {
		return {
			icon: DEFAULT_CATEGORY_ICON,
			color: DEFAULT_CATEGORY_COLOR,
			configured: false
		};
	}
	const seed = hashLabel(key);
	return {
		icon: CATEGORY_ICON_CHOICES[seed % CATEGORY_ICON_CHOICES.length],
		color: CATEGORY_COLOR_PRESETS[seed % CATEGORY_COLOR_PRESETS.length],
		configured: true
	};
}

export function buildUsedStyleMaps(
	categoryTopics: readonly TopicInfo[],
	excludeTopicId: number | null = null
): { usedIcons: Map<string, string>; usedColors: Map<string, string> } {
	const usedIcons = new Map<string, string>();
	const usedColors = new Map<string, string>();
	for (const topic of categoryTopics) {
		if (excludeTopicId !== null && topic.id === excludeTopicId) {
			continue;
		}
		if (topic.icon) {
			usedIcons.set(topic.icon, topic.label);
		}
		if (topic.color) {
			usedColors.set(topic.color.toLowerCase(), topic.label);
		}
	}
	return { usedIcons, usedColors };
}

export function pickUnusedStyle(categoryTopics: readonly TopicInfo[]): { icon: string; color: string } {
	const { usedIcons, usedColors } = buildUsedStyleMaps(categoryTopics);
	const icon =
		CATEGORY_ICON_CHOICES.find((choice) => !usedIcons.has(choice)) ?? DEFAULT_CATEGORY_ICON;
	const color =
		CATEGORY_COLOR_PRESETS.find((preset) => !usedColors.has(preset)) ?? DEFAULT_CATEGORY_COLOR;
	return { icon, color };
}
