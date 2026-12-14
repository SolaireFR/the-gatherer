// Textes du projet en anglais : langue de référence (clés acceptées par t(), textes de repli des autres langues).
// Ajouter une langue = ajouter src/lib/i18n/<code>.ts (ex : de.ts) : export default { … } satisfies Translation<typeof en>;
// Textes du moteur (common.*, auth.*, files.title…) : utilisables directement dans t(), surchargeables ici.
import type { Dictionary } from '@solairefr/gosvelte-front/i18n/i18n.svelte.js';

const en = {
	nav: { admin: 'Administration' },
	news: {
		title: 'News',
		description: "Yesterday's news, gathered every night at midnight by the AI: general, tech, and alternatives to the technologies you use.",
		sections: { generales: 'General', tech: 'Tech' },
		count: (p) => `${p.count} news`,
		empty: 'No news for this selection.',
		noDays: 'No news yet: the first fetch happens at midnight, or can be started from the',
		loadFailed: 'Could not load the news: {error}',
		markSeenFailed: 'Could not save viewed news: {error}',
		showDescription: 'Show description',
		hideDescription: 'Hide description'
	},
	favorites: {
		title: 'Favorites',
		description: 'All the news marked as favorite.',
		count: (p) => `${p.count} favorite${Number(p.count) === 1 ? '' : 's'}`,
		empty: 'No favorites yet: click the star of a news item to add it.',
		add: 'Add to favorites: {title}',
		remove: 'Remove from favorites: {title}',
		toggleFailed: 'Could not update the favorite: {error}'
	},
	topics: {
		title: 'Configuration',
		description: 'Technologies and interests, suggested categories, and blocked topics, sent to the AI on every fetch.',
		intro: 'Sent to the AI on every fetch (every night at midnight). The prompt text can be edited in Administration > Settings (NEWS_PROMPT).',
		tech: {
			title: 'Technologies & interests',
			hint: 'Topics and technologies to prioritize in the Tech section (releases, new tools, standards, alternatives).',
			placeholder: 'E.g. Go, Docker, HTTP QUERY, PostgreSQL…',
			empty: 'No followed topic.'
		},
		category: {
			title: 'Suggested categories',
			hint: 'Non-exhaustive list: the AI picks 1 category per news item, preferring this list. Click a category to customize its icon and color.',
			placeholder: 'E.g. AI, Security, Development…',
			empty: 'No category: free choice.'
		},
		style: {
			toggle: 'Choose icon and color',
			editTitle: 'Style for "{label}"',
			icon: 'Icon',
			customIcon: 'Custom icon or emoji',
			color: 'Color',
			customColor: 'Custom color',
			save: 'Save',
			updated: 'Style for "{label}" updated.',
			usedBy: 'Already used by "{label}"'
		},
		exclude: {
			title: 'Blocked topics',
			hint: 'Left out of every section.',
			placeholder: 'E.g. crypto, politics, sports…',
			empty: 'No blocked topic.'
		},
		label: 'Label',
		add: 'Add',
		added: '« {label} » added.',
		deleted: '« {label} » removed.',
		deleteName: 'Remove {label}',
		loadFailed: 'Could not load the configuration: {error}',
		saveFailed: 'Could not add: {error}',
		deleteFailed: 'Could not remove: {error}'
	},
	journal: {
		title: 'Journal',
		description: 'History of the news fetches: prompt sent to the AI and result.',
		intro: 'Each fetch (every night at midnight, or started by hand) asks the AI for the news of the previous day.',
		start: "Fetch yesterday's news",
		started: 'Fetch of {day} started: refresh in a few minutes.',
		startFailed: 'Could not start the fetch: {error}',
		loadFailed: 'Could not load the journal: {error}',
		empty: 'No fetch yet.',
		date: 'Date',
		day: 'News of',
		model: 'Model',
		saved: 'Saved',
		status: 'Result',
		ok: 'OK',
		failed: 'Failed',
		prompt: 'Prompt',
		promptTitle: 'Prompt of {date}'
	},
	admin: {
		groups: { news: 'News' },
		setting: {
			MISTRAL_MODEL: 'Mistral model asked for the news',
			MISTRAL_TEMPERATURE: 'Model temperature, from 0 (factual) to 1.5',
			NEWS_PROMPT: 'Prompt sent to the AI every night. Variables: {date} (required), {technologies}, {exclusions}, {categories} (Configuration page). The JSON format of the answer is added automatically.'
		}
	},
	privacy: {
		sections: {
			news_views: {
				title: 'Viewed news',
				text: 'Identifiers of news items you have displayed and when they were viewed. Purpose: distinguish unseen news and days with unread news. Legal basis: performance of the contract.',
				retention: 'kept as long as your account exists, deleted with your account.'
			}
		}
	},
	errors: {
		news: {
			dayInvalid: 'Day expected as YYYY-MM-DD',
			notFound: 'News not found',
			topicKindInvalid: 'Unknown list',
			topicLabelInvalid: 'Label required ({max} characters maximum)',
			topicIconInvalid: 'Icon too long ({max} characters maximum)',
			topicColorInvalid: 'Color expected as hex (#rrggbb)',
			topicIconUsed: 'This icon is already used by "{label}"',
			topicColorUsed: 'This color is already used by "{label}"',
			topicExists: '« {label} » is already in the list',
			topicNotFound: 'Entry not found',
			fetchRunning: 'A fetch is already running'
		}
	}
} satisfies Dictionary;

export default en;

declare module '@solairefr/gosvelte-front/i18n/i18n.svelte.js' {
	interface Register {
		dictionary: typeof en;
	}
}
