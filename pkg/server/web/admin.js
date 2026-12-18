    // =========================================================
    // 1. CENTRALIZED ICON REGISTRY (LUCIDE VECTOR ICONS)
    // =========================================================
    const ICONS = {
        'sun': '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>',
        'moon': '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
        'monitor': '<rect width="20" height="14" x="2" y="3" rx="2"/><line x1="8" x2="16" y1="21" y2="21"/><line x1="12" x2="12" y1="17" y2="21"/>',
        'radio': '<path d="M4.9 19.1C1 15.2 1 8.8 4.9 4.9"/><path d="M7.8 16.2c-2.3-2.3-2.3-6.1 0-8.5"/><circle cx="12" cy="12" r="2"/><path d="M16.2 7.8c2.3 2.3 2.3 6.1 0 8.5"/><path d="M19.1 4.9C23 8.8 23 15.1 19.1 19"/>',
        'globe': '<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>',
        'users': '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
        'user': '<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>',
        'zap': '<path d="M4 14a1 1 0 0 1-.78-1.63l9.9-10.2a.5.5 0 0 1 .86.46l-1.92 6.02A1 1 0 0 0 13 10h7a1 1 0 0 1 .78 1.63l-9.9 10.2a.5.5 0 0 1-.86-.46l1.92-6.02A1 1 0 0 0 11 14z"/>',
        'shield': '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>',
        'scroll-text': '<path d="M15 12h-5"/><path d="M15 8h-5"/><path d="M19 17V5a2 2 0 0 0-2-2H4"/><path d="M8 21h12a2 2 0 0 0 2-2v-1a1 1 0 0 0-1-1H11a1 1 0 0 0-1 1v1a2 2 0 1 1-4 0V5a2 2 0 1 0-4 0v2a1 1 0 0 0 1 1h3"/>',
        'tv': '<rect width="20" height="15" x="2" y="7" rx="2" ry="2"/><polyline points="17 2 12 7 7 2"/>',
        'film': '<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M7 3v18"/><path d="M3 7.5h4"/><path d="M3 12h18"/><path d="M3 16.5h4"/><path d="M17 3v18"/><path d="M17 7.5h4"/><path d="M17 16.5h4"/>',
        'clapperboard': '<path d="M20.2 6 3 11l-.9-2.4c-.3-1.1.3-2.2 1.3-2.5l13.5-4c1.1-.3 2.2.3 2.5 1.3Z"/><path d="m6.2 5.3 3.1 3.9"/><path d="m12.4 3.4 3.1 4"/><path d="M3 11h18v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>',
        'refresh-cw': '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>',
        'save': '<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>',
        'arrow-up-circle': '<circle cx="12" cy="12" r="10"/><path d="m16 12-4-4-4 4"/><path d="M12 16V8"/>',
        'plus': '<path d="M5 12h14"/><path d="M12 5v14"/>',
        'play': '<polygon points="6 3 20 12 6 21 6 3"/>',
        'pencil': '<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/><path d="m15 5 4 4"/>',
        'trash-2': '<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/><line x1="10" x2="10" y1="11" y2="17"/><line x1="14" x2="14" y1="11" y2="17"/>',
        'eye': '<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>',
        'eye-off': '<path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/>',
        'copy': '<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
        'check': '<path d="M20 6 9 17l-5-5"/>',
        'x': '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
        'alert-triangle': '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
        'info': '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
        'check-circle-2': '<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>',
        'x-circle': '<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>',
        'sliders': '<line x1="4" x2="4" y1="21" y2="14"/><line x1="4" x2="4" y1="10" y2="3"/><line x1="12" x2="12" y1="21" y2="12"/><line x1="12" x2="12" y1="8" y2="3"/><line x1="20" x2="20" y1="21" y2="16"/><line x1="20" x2="20" y1="12" y2="3"/><line x1="2" x2="6" y1="14" y2="14"/><line x1="10" x2="14" y1="8" y2="8"/><line x1="18" x2="22" y1="16" y2="16"/>',
        'chevron-down': '<path d="m6 9 6 6 6-6"/>',
        'chevron-right': '<path d="m9 18 6-6-6-6"/>',
        'folder': '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
        'layout-grid': '<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>',
        'calendar': '<path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/>',
        'bar-chart-2': '<line x1="18" x2="18" y1="20" y2="10"/><line x1="12" x2="12" y1="20" y2="4"/><line x1="6" x2="6" y1="20" y2="14"/>',
        'settings': '<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>',
        'bell': '<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>',
        'link': '<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>',
        'terminal': '<polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/>',
        'server': '<rect width="20" height="8" x="2" y="2" rx="2" ry="2"/><rect width="20" height="8" x="2" y="14" rx="2" ry="2"/><line x1="6" x2="6.01" y1="6" y2="6"/><line x1="6" x2="6.01" y1="18" y2="18"/>',
        'lock': '<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
        'external-link': '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
        'download': '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/>',
        'activity': '<path d="M22 12h-2.48a2 2 0 0 0-1.93 1.46l-2.35 8.36a.25.25 0 0 1-.48 0L9.24 2.18a.25.25 0 0 0-.48 0l-2.35 8.36A2 2 0 0 1 4.49 12H2"/>',
        'wifi': '<path d="M12 20h.01"/><path d="M2 8.82a15 15 0 0 1 20 0"/><path d="M5 12.859a10 10 0 0 1 14 0"/><path d="M8.5 16.429a5 5 0 0 1 7 0"/>',
        'search': '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>',
        'stop-circle': '<circle cx="12" cy="12" r="10"/><rect width="6" height="6" x="9" y="9" rx="1"/>',
        'sparkles': '<path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z"/>',
        'clock': '<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>'
    };

    function icon(name, size = 16, cls = '') {
        const body = ICONS[name] || ICONS['info'];
        return `<svg class="lucide-icon ${cls}" width="${size}" height="${size}" viewBox="0 0 24 24" aria-hidden="true">${body}</svg>`;
    }

    function hydrateIcons(root = document) {
        root.querySelectorAll('[data-icon]').forEach(node => {
            const name = node.getAttribute('data-icon');
            const size = parseInt(node.getAttribute('data-size') || '16', 10);
            const cls = node.getAttribute('class') || '';
            node.outerHTML = icon(name, size, cls);
        });
    }

    // =========================================================
    // 2. CENTRALIZED THEME MANAGER (SINGLE SOURCE OF TRUTH)
    // =========================================================
    const ThemeManager = (() => {
        const STORAGE_KEY = 'iptv_proxy_theme';
        const VALID_MODES = new Set(['light', 'dark', 'system']);
        let mediaQuery = null;

        function getStoredMode() {
            try {
                const raw = localStorage.getItem(STORAGE_KEY);
                return VALID_MODES.has(raw) ? raw : 'system';
            } catch (_) {
                return 'system';
            }
        }

        function resolveTheme(mode) {
            if (mode === 'light' || mode === 'dark') return mode;
            const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
            return prefersDark ? 'dark' : 'light';
        }

        function apply(mode) {
            const safeMode = VALID_MODES.has(mode) ? mode : 'system';
            const resolved = resolveTheme(safeMode);
            const root = document.documentElement;
            root.setAttribute('data-theme', resolved);
            root.setAttribute('data-theme-mode', safeMode);
            root.style.colorScheme = resolved;
            syncControls(resolved);
            return resolved;
        }

        function syncControls(mode) {
            document.querySelectorAll('#themeSwitcher [data-theme-choice]').forEach(btn => {
                const choice = btn.getAttribute('data-theme-choice');
                const isActive = choice === mode;
                btn.classList.toggle('active', isActive);
                btn.setAttribute('aria-pressed', String(isActive));
            });
        }

        function setMode(mode) {
            const safeMode = VALID_MODES.has(mode) ? mode : 'system';
            try {
                localStorage.setItem(STORAGE_KEY, safeMode);
            } catch (_) {}
            apply(safeMode);
        }

        function init() {
            const current = getStoredMode();
            apply(current);
            if (window.matchMedia) {
                mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
                const onSystemChange = () => {
                    if (getStoredMode() === 'system') {
                        apply('system');
                    }
                };
                if (mediaQuery.addEventListener) {
                    mediaQuery.addEventListener('change', onSystemChange);
                } else if (mediaQuery.addListener) {
                    mediaQuery.addListener(onSystemChange);
                }
            }
        }

        return { init, setMode, getMode: getStoredMode, getResolvedTheme: () => resolveTheme(getStoredMode()) };
    })();

    // =========================================================
    // 3. APPLICATION STATE & HELPERS
    // =========================================================
    const el = (id) => document.getElementById(id);
    let state = {
        providers: [],
        users: [],
        streams: [],
        epgCatalog: [],
        epgLiveStreams: [],
        epgCustomMappings: {},
        epgCustomMappingSources: {},
        epgCustomMappingUpdated: {},
        epgCustomOffsets: {},
        epgSourceOptions: [],
        epgCompareSelectedStream: null,
        epgCompareSelectedChannel: null,
        epgMatchReviewLoaded: false,
        epgCompareGuideBeforeID: '',
        epgGuideSelectedCountry: '',
        epgGuideSelectedCategory: '',
        epgGuideExpandedCountry: '',
        epgGuideSelectionRestored: false,
        epgGuideSchedules: {},
        epgGuideWindowStart: 0,
        epgGuideSchedulePending: new Set(),
        epgGuideSchedulePromises: {},
        epgGuideFetchGeneration: 0,
        epgGuidePlayer: null,
        defaultUser: '',
        live: [], vod: [], series: [],
        filters: { allowed_live_categories: [], allowed_vod_categories: [], allowed_series_categories: [] },
        currentTab: 'provider',
        activeStreamCount: 0,
        backupTestResults: {},
        backupTestsRun: {},
        backupTestState: {
            running: false,
            cancelled: false,
            abortController: null,
            total: 0,
            completed: 0,
            online: 0,
            offline: 0,
            testingKeys: new Set(),
            queuedKeys: new Set()
        },
        activeGroupFilter: { live: 'ALL', vod: 'ALL', series: 'ALL' },
        viewMode: { live: 'grouped', vod: 'grouped', series: 'grouped' },
        collapsedGroups: { live: {}, vod: {}, series: {} },
        collapsedSubgroups: {},
        renderedTabs: { live: false, vod: false, series: false },
        epgSourcesLoaded: false,
        customMusicLoaded: false
    };

    function ensureCategoryTabRendered(type) {
        if (state.renderedTabs[type]) return;
        if (state[type] && state[type].length > 0) {
            renderList(type);
        }
        state.renderedTabs[type] = true;
    }

    function switchTab(type) {
        state.currentTab = type;
        if (type !== 'live' && typeof stopEPGGuidePreview === 'function') stopEPGGuidePreview();
        document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
        document.querySelectorAll('.tab-content').forEach(t => t.classList.remove('active'));

        const targetTabBtn = document.getElementById(`tab-${type}`);
        const targetContent = document.getElementById(type === 'epg' ? 'liveTab' : `${type}Tab`);
        if (targetTabBtn) {
            targetTabBtn.classList.add('active');
            if (targetTabBtn.scrollIntoView) {
                targetTabBtn.scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'center' });
            }
        }
        if (targetContent) targetContent.classList.add('active');
        const headerSettingsBtn = document.getElementById('headerSettingsBtn');
        if (headerSettingsBtn) headerSettingsBtn.classList.toggle('active', type === 'settings');

        if (type === 'live' || type === 'vod' || type === 'series') {
            ensureCategoryTabRendered(type);
        }

        if (type === 'users') {
            loadUsers();
            stopLogsAutoRefresh();
        } else if (type === 'streams') {
            loadStreams();
            stopLogsAutoRefresh();
        } else if (type === 'vpn') {
            loadVpnProxy();
            stopLogsAutoRefresh();
        } else if (type === 'logs') {
            fetchLogs();
            startLogsAutoRefresh();
        } else if (type === 'settings') {
            stopLogsAutoRefresh();
            if (typeof loadV2Settings === 'function') loadV2Settings();
        } else if (type === 'epg') {
            if (!state.epgSourcesLoaded) {
                state.epgSourcesLoaded = true;
                loadEPGSources();
            }
            renderEPGProviderTVGuide();
            if (!state.epgMatchReviewLoaded) loadEPGMatchReview();
            ['liveSubBtn-categories', 'liveSubBtn-music'].forEach(id => { const b = el(id); if (b) b.style.display = 'none'; });
            ['liveSubBtn-epg-sources', 'liveSubBtn-epg-guide'].forEach(id => { const b = el(id); if (b) b.style.display = ''; });
            if (typeof switchLiveSubTab === 'function') switchLiveSubTab('epg-sources');
            stopLogsAutoRefresh();
        } else if (type === 'live') {
            if (!state.epgSourcesLoaded) {
                state.epgSourcesLoaded = true;
                loadEPGSources();
            }
            if (!state.customMusicLoaded) {
                state.customMusicLoaded = true;
                loadCustomMusicChannels();
            }
            renderEPGProviderTVGuide();
            if (!state.epgMatchReviewLoaded) loadEPGMatchReview();
            ['liveSubBtn-categories', 'liveSubBtn-music'].forEach(id => { const b = el(id); if (b) b.style.display = ''; });
            ['liveSubBtn-epg-sources', 'liveSubBtn-epg-guide'].forEach(id => { const b = el(id); if (b) b.style.display = 'none'; });
            if (typeof switchLiveSubTab === 'function') switchLiveSubTab('categories');
            stopLogsAutoRefresh();
        } else {
            stopLogsAutoRefresh();
        }
    }

    function switchLiveSubTab(sub) {
        if (sub !== 'epg-guide' && typeof stopEPGGuidePreview === 'function') {
            stopEPGGuidePreview();
        }
        document.querySelectorAll('.live-subtab').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.live-subpanel').forEach(p => p.classList.remove('active'));
        const btn = document.getElementById(`liveSubBtn-${sub}`);
        const panel = document.getElementById(`liveSub-${sub}`);
        if (btn) btn.classList.add('active');
        if (panel) panel.classList.add('active');

        if (sub === 'epg-sources' && !state.epgSourcesLoaded) {
            state.epgSourcesLoaded = true;
            loadEPGSources();
        } else if (sub === 'epg-guide') {
            renderEPGProviderTVGuide();
            if (!state.epgMatchReviewLoaded) loadEPGMatchReview();
        } else if (sub === 'music' && !state.customMusicLoaded) {
            state.customMusicLoaded = true;
            loadCustomMusicChannels();
        }
    }

    function togglePasswordVisibility(inputId) {
        const input = document.getElementById(inputId);
        if (!input) return;
        const nextType = input.type === 'password' ? 'text' : 'password';
        input.type = nextType;
        const wrapper = input.parentElement;
        if (wrapper) {
            const btn = wrapper.querySelector('.toggle-pwd');
            if (btn) {
                btn.innerHTML = icon(nextType === 'text' ? 'eye-off' : 'eye', 16);
            }
        }
    }

    function toggleModalRefererOverride() {
        const wrap = document.getElementById('modalCustomRefererWrapper');
        wrap.style.display = wrap.style.display === 'none' ? 'block' : 'none';
    }

    function setModalUAPreset(type) {
        const input = document.getElementById('modalUA');
        switch (type) {
            case 'smarters':
                input.value = 'IPTVSmartersPro';
                break;
            case 'tivimate':
                input.value = 'TiviMate/4.7.0 (Android TV)';
                break;
            case 'chrome':
                input.value = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36';
                break;
            case 'vlc':
                input.value = 'VLC/3.0.18 LibVLC/3.0.18';
                break;
        }
    }

    // =========================================================
    // 4. PROVIDERS MANAGEMENT
    // =========================================================
    async function loadProviders() {
        try {
            const res = await fetch('/admin/api/providers');
            if (!res.ok) throw new Error('Failed to load providers');
            const data = await res.json();
            state.providers = data.providers || [];
            renderProviders();
        } catch (e) {
            console.error('Error loading providers:', e);
            document.getElementById('providersListContainer').innerHTML = `
                <div class="status-callout error">
                    Failed to load providers: ${escapeHtml(e.message)}
                </div>
            `;
        }
    }

    function renderProviders() {
        const container = document.getElementById('providersListContainer');
        renderFailoverPool();
        if (!state.providers || state.providers.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <div class="empty-state-icon">${icon('globe', 24)}</div>
                    <div class="empty-state-title">No IPTV Providers Configured</div>
                    <p class="subtitle" style="margin-bottom:1.25rem;">Add your primary and secondary IPTV subscriptions to aggregate them into a single playlist.</p>
                    <button type="button" class="btn" onclick="openProviderModal(-1)">
                        ${icon('plus', 15)}
                        <span>Add Your First Provider</span>
                    </button>
                </div>
            `;
            return;
        }

        let html = '';
        state.providers.forEach((prov, idx) => {
            const isEnabled = prov.enabled !== false;
            const activeURL = cleanUrl(prov.xtream_base_url || '');
            const backupCount = (prov.backup_urls || []).filter(url =>
                cleanUrl(String(url)) && cleanUrl(String(url)) !== activeURL
            ).length;
            const statusBadge = state.activeStreamCount > 0 ? '<span class="badge badge-green">ONLINE</span>' : '';

            html += `
                <div class="provider-item-card ${!isEnabled ? 'disabled' : ''}">
                    <div class="provider-card-top">
                        <div class="provider-card-title">
                            ${icon('radio', 18, 'icon-accent')}
                            <span>${escapeHtml(prov.name || 'Provider ' + (idx + 1))}</span>
                            <span id="providerStreamBadge-${idx}">${statusBadge}</span>
                        </div>
                        <div style="display:flex; align-items:center; gap:12px;">
                            <label class="switch-toggle" title="Toggle to enable/disable this provider from the aggregated playlist">
                                <input type="checkbox" ${isEnabled ? 'checked' : ''} onchange="toggleProviderEnabled(${idx})">
                                <span>${isEnabled ? 'Active in Pool' : 'Disabled'}</span>
                            </label>
                        </div>
                    </div>
                    <div class="provider-card-meta">
                        <div>Server: <code>${escapeHtml(prov.xtream_base_url || 'Not configured')}</code></div>
                        <div>User: <code>${escapeHtml(prov.xtream_user || '-')}</code></div>
                        <div>Failover Pool: <span>${backupCount > 0 ? backupCount + ' backup server(s)' : 'No backups'}</span></div>
                        <div>UA: <span>${escapeHtml(prov.user_agent || 'IPTVSmartersPro')}</span></div>
                    </div>
                    <div class="provider-card-actions">
                        <button type="button" class="btn btn-secondary btn-sm" id="testProvBtn-${idx}" onclick="testSingleProvider(${idx})">
                            ${icon('activity', 14)}
                            <span>Test Server</span>
                        </button>
                        <button type="button" class="btn btn-secondary btn-sm" onclick="openProviderModal(${idx})">
                            ${icon('pencil', 14)}
                            <span>Edit</span>
                        </button>
                        <button type="button" class="btn btn-danger btn-sm" onclick="deleteProvider(${idx})">
                            ${icon('trash-2', 14)}
                            <span>Delete</span>
                        </button>
                    </div>
                </div>
            `;
        });

        container.innerHTML = html;
    }

    function updateProviderStreamBadges() {
        (state.providers || []).forEach((_, idx) => {
            const badgeContainer = document.getElementById(`providerStreamBadge-${idx}`);
            if (badgeContainer) {
                badgeContainer.innerHTML = state.activeStreamCount > 0
                    ? '<span class="badge badge-green">ONLINE</span>'
                    : '';
            }
        });
    }

    function renderFailoverPool() {
        const { testingKeys, queuedKeys, running } = state.backupTestState;
        const sortByLatency = (a, b) => {
            const aOnline = !!(a.test && a.test.online);
            const bOnline = !!(b.test && b.test.online);
            if (aOnline !== bOnline) return aOnline ? -1 : 1;
            if (aOnline && bOnline) {
                const latencyOrder = (a.test.latency_ms || Number.MAX_SAFE_INTEGER) - (b.test.latency_ms || Number.MAX_SAFE_INTEGER);
                if (latencyOrder) return latencyOrder;
            }
            return a.url.localeCompare(b.url, undefined, { sensitivity: 'base' });
        };

        const groups = (state.providers || []).map((prov, idx) => {
            const name = prov.name || 'Provider ' + (idx + 1);
            const providerId = prov.id || name;
            const previousGroup = document.getElementById(`backupProviderDetails-${idx}`);
            const open = previousGroup ? previousGroup.open : idx === 0;
            const backups = (prov.backup_urls || [])
                .filter(url => cleanUrl(String(url)) && cleanUrl(String(url)) !== cleanUrl(prov.xtream_base_url || ''))
                .map(url => {
                    const normalizedUrl = cleanUrl(String(url));
                    const key = `${providerId}|${normalizedUrl}`;
                    return {
                        url: String(url),
                        providerId: prov.id || '',
                        providerKey: providerId,
                        test: state.backupTestResults[key] || null
                    };
                })
                .sort((a, b) => a.url.localeCompare(b.url, undefined, { sensitivity: 'base' }));
            const activeURL = cleanUrl(prov.xtream_base_url || '');
            const activeKey = activeURL ? `${providerId}|${activeURL}` : '';
            const includeActive = !!(activeURL && (state.backupTestsRun[providerId] || testingKeys.has(activeKey) || queuedKeys.has(activeKey)));
            const activeServer = includeActive
                ? [{
                    url: prov.xtream_base_url,
                    providerId: prov.id || '',
                    providerKey: providerId,
                    isDefault: true,
                    test: state.backupTestResults[activeKey] || null
                }]
                : [];
            const rawServers = [...activeServer, ...backups];
            const isTestingProvider = rawServers.some(s => {
                const k = `${providerId}|${cleanUrl(s.url)}`;
                return testingKeys.has(k) || queuedKeys.has(k);
            });

            const testButtonId = `testProviderBackupsBtn-${idx}`;
            let rows = '<tr><td colspan="4" class="subtitle">No backup servers configured.</td></tr>';
            if (rawServers.length) {
                if (isTestingProvider) {
                    const testingList = [];
                    const queuedList = [];
                    const completedList = [];
                    rawServers.forEach(server => {
                        const k = `${providerId}|${cleanUrl(server.url)}`;
                        if (testingKeys.has(k)) testingList.push(server);
                        else if (queuedKeys.has(k)) queuedList.push(server);
                        else if (server.test) completedList.push(server);
                        else queuedList.push(server);
                    });
                    completedList.sort(sortByLatency);

                    const queueSections = [
                        { title: 'Testing', badgeClass: 'badge-info', list: testingList },
                        { title: 'Queue', badgeClass: '', list: queuedList },
                        { title: 'Completed', badgeClass: 'badge-green', list: completedList, note: ' · sorted by speed' }
                    ].filter(sec => sec.list.length > 0);

                    rows = queueSections.map(sec => `
                        <tr class="backup-status-group-row"><td colspan="4"><span class="badge ${sec.badgeClass}">${escapeHtml(sec.title)}</span> <span class="subtitle">${sec.list.length} server${sec.list.length === 1 ? '' : 's'}${sec.note || ''}</span></td></tr>
                        ${sec.list.map(server => renderBackupServerRow(server, idx)).join('')}
                    `).join('');
                } else if (state.backupTestsRun[providerId]) {
                    const servers = [...rawServers].sort((a, b) => {
                        if (!!a.isDefault !== !!b.isDefault) return a.isDefault ? -1 : 1;
                        return sortByLatency(a, b);
                    });
                    const groupedServers = new Map();
                    servers.forEach(server => {
                        const group = server.isDefault
                            ? 'Current Server'
                            : !server.test
                                ? 'Untested'
                                : server.test.online ? 'Status Online' : 'Status Offline';
                        if (!groupedServers.has(group)) groupedServers.set(group, []);
                        groupedServers.get(group).push(server);
                    });
                    const groupNames = Array.from(groupedServers.keys()).sort((a, b) => {
                        const rank = name => name === 'Current Server' ? 0 : name === 'Status Online' ? 1 : name === 'Status Offline' ? 2 : 3;
                        return rank(a) - rank(b) || a.localeCompare(b, undefined, { sensitivity: 'base' });
                    });
                    rows = groupNames.map(group => `
                        <tr class="backup-status-group-row"><td colspan="4"><span class="badge ${group === 'Current Server' || group === 'Status Online' ? 'badge-green' : group === 'Status Offline' ? 'badge-danger' : ''}">${escapeHtml(group)}</span>${group === 'Current Server' ? '' : ` <span class="subtitle">${groupedServers.get(group).length} server${groupedServers.get(group).length === 1 ? '' : 's'}</span>`}</td></tr>
                        ${groupedServers.get(group).map(server => renderBackupServerRow(server, idx)).join('')}
                    `).join('');
                } else {
                    rows = rawServers.map(server => renderBackupServerRow(server, idx)).join('');
                }
            }

            return `
                <details class="backup-provider-details" id="backupProviderDetails-${idx}" ${open ? 'open' : ''}>
                    <summary>
                        <span class="details-summary-left">
                            <strong>${escapeHtml(name)}</strong>
                            <span class="badge">${backups.length} Backup${backups.length === 1 ? '' : 's'}</span>
                        </span>
                        <span class="details-summary-hint">
                            <span>Details</span>
                            <i data-icon="chevron-down" data-size="14"></i>
                        </span>
                    </summary>
                    <div class="backup-provider-body">
                        <div class="table-responsive">
                            <table class="url-list-table backup-server-table">
                                <thead>
                                    <tr>
                                        <th>Server URL</th>
                                        <th>Speed / Latency</th>
                                        <th>Account Details</th>
                                        <th style="text-align:right;">Actions</th>
                                    </tr>
                                </thead>
                                <tbody>${rows}</tbody>
                            </table>
                        </div>
                    </div>
                </details>
            `;
        });

        const totalBackups = groups.reduce((total, _, idx) => {
            const prov = state.providers[idx];
            return total + (prov.backup_urls || []).filter(url => cleanUrl(String(url)) && cleanUrl(String(url)) !== cleanUrl(prov.xtream_base_url || '')).length;
        }, 0);
        document.getElementById('provBadge').innerText = (state.providers || []).length;
        const providerCount = (state.providers || []).length;
        document.getElementById('failoverPoolCount').innerText = `${providerCount} Provider${providerCount === 1 ? '' : 's'}`;
        document.getElementById('backupProviderSections').innerHTML = groups.length
            ? groups.join('')
            : '<div class="subtitle">No providers configured.</div>';
        if (typeof hydrateIcons === 'function') hydrateIcons();
    }

    function renderBackupServerRow(backup, providerIdx) {
        const key = `${backup.providerKey}|${cleanUrl(backup.url)}`;
        const isTesting = state.backupTestState.testingKeys.has(key);
        const isQueued = state.backupTestState.queuedKeys.has(key);
        const result = backup.test;
        let speed = (isTesting || isQueued) ? '' : 'Unknown';
        if (!isTesting && !isQueued && result && result.latency_ms > 0) {
            const latencyColor = !result.online || result.latency_ms > 900
                ? 'var(--danger)'
                : result.latency_ms >= 500
                    ? 'var(--warning)'
                    : 'var(--success)';
            speed = `<span class="backup-server-latency" style="color:${latencyColor};">${icon('zap', 13)} ${result.latency_ms}&nbsp;ms</span>`;
        }
        const accountDetails = (!isTesting && !isQueued && result)
            ? [
                result.online ? '' : (result.message || ''),
                result.exp_date ? `Exp: ${result.exp_date}` : '',
                result.max_connections ? `Max Conn: ${result.max_connections}` : '',
                result.categories_count ? `${result.categories_count} live categories` : ''
            ].filter(Boolean).join(' · ') || result.message || 'Unknown'
            : (isTesting ? 'Checking connection...' : isQueued ? 'In queue' : 'Unknown');
        const actions = backup.isDefault ? '' : `
            <div class="backup-server-actions">
                <button type="button" class="btn btn-test btn-sm" onclick="joinServer('${escapeHtml(escapeJs(backup.url))}', '${escapeHtml(escapeJs(backup.providerId))}')" title="Switch" aria-label="Switch">${icon('zap', 14)}<span class="backup-switch-label"> Switch</span></button>
                <button type="button" class="btn btn-danger btn-sm" onclick="deleteBackupServer(${providerIdx}, '${escapeHtml(escapeJs(backup.url))}', this)" title="Delete" aria-label="Delete">${icon('trash-2', 14)}</button>
            </div>
        `;

        const rowClasses = [
            backup.isDefault ? 'backup-current-server-row' : '',
            isTesting ? 'backup-testing-row' : '',
            (!isTesting && !isQueued && !result) ? 'backup-untested-row' : ''
        ].filter(Boolean).join(' ');

        return `
            <tr class="${rowClasses}">
                <td><code>${escapeHtml(backup.url)}</code></td>
                <td>${speed}</td>
                <td>${escapeHtml(accountDetails)}</td>
                <td style="text-align:right; white-space:nowrap;">${actions}</td>
            </tr>
        `;
    }

    function openProviderModal(idx) {
        document.getElementById('modalProvIndex').value = idx;
        const modal = document.getElementById('providerModal');
        const title = document.getElementById('modalTitle');

        if (idx >= 0 && state.providers[idx]) {
            const p = state.providers[idx];
            title.innerText = `Edit Provider: ${p.name || 'Provider ' + (idx + 1)}`;
            document.getElementById('modalProvName').value = p.name || '';
            document.getElementById('modalProvEnabled').checked = p.enabled !== false;
            document.getElementById('modalBaseURL').value = p.xtream_base_url || '';
            document.getElementById('modalBackupURLs').value = (p.backup_urls || []).join('\n');
            document.getElementById('modalUser').value = p.xtream_user || '';
            document.getElementById('modalPassword').value = p.xtream_password || '';
            document.getElementById('modalUA').value = p.user_agent || 'IPTVSmartersPro';

            if (p.referer && p.referer !== p.xtream_base_url) {
                document.getElementById('modalReferer').value = p.referer;
                document.getElementById('modalCustomRefererWrapper').style.display = 'block';
            } else {
                document.getElementById('modalReferer').value = '';
                document.getElementById('modalCustomRefererWrapper').style.display = 'none';
            }
        } else {
            title.innerText = 'Add New IPTV Provider';
            document.getElementById('modalProvName').value = `Provider ${state.providers.length + 1}`;
            document.getElementById('modalProvEnabled').checked = true;
            document.getElementById('modalBaseURL').value = '';
            document.getElementById('modalBackupURLs').value = '';
            document.getElementById('modalUser').value = '';
            document.getElementById('modalPassword').value = '';
            document.getElementById('modalUA').value = 'IPTVSmartersPro';
            document.getElementById('modalReferer').value = '';
            document.getElementById('modalCustomRefererWrapper').style.display = 'none';
        }

        modal.classList.add('open');
    }

    function closeProviderModal() {
        document.getElementById('providerModal').classList.remove('open');
    }

    async function saveProviderFromModal() {
        const idx = parseInt(document.getElementById('modalProvIndex').value, 10);
        const name = document.getElementById('modalProvName').value.trim() || `Provider ${state.providers.length + 1}`;
        const baseURL = document.getElementById('modalBaseURL').value.trim();
        const user = document.getElementById('modalUser').value.trim();
        const pass = document.getElementById('modalPassword').value.trim();
        const ua = document.getElementById('modalUA').value.trim() || 'IPTVSmartersPro';
        const referer = document.getElementById('modalReferer').value.trim();
        const enabled = document.getElementById('modalProvEnabled').checked;

        const rawBackups = document.getElementById('modalBackupURLs').value;
        const backupURLs = rawBackups.split('\n').map(l => l.trim()).filter(l => l.length > 0);

        if (!baseURL || !user || !pass) {
            showToast('Please fill in Provider Server URL, Username, and Password', 'warning');
            return;
        }

        const newProv = {
            id: (idx >= 0 && state.providers[idx] && state.providers[idx].id) ? state.providers[idx].id : `provider_${Date.now()}`,
            name: name,
            enabled: enabled,
            xtream_base_url: baseURL,
            backup_urls: backupURLs,
            xtream_user: user,
            xtream_password: pass,
            referer: referer || baseURL,
            user_agent: ua
        };

        if (idx >= 0 && idx < state.providers.length) {
            state.providers[idx] = newProv;
        } else {
            state.providers.push(newProv);
        }

        closeProviderModal();
        await saveAllProviders();
    }

    async function toggleProviderEnabled(idx) {
        if (state.providers[idx]) {
            state.providers[idx].enabled = !state.providers[idx].enabled;
            renderProviders();
            await saveAllProviders();
        }
    }

    async function deleteProvider(idx) {
        if (!confirm(`Are you sure you want to remove "${state.providers[idx].name || 'this provider'}"?`)) {
            return;
        }
        state.providers.splice(idx, 1);
        renderProviders();
        await saveAllProviders();
    }

    async function deleteBackupServer(providerIdx, backupURL, button) {
        const provider = state.providers[providerIdx];
        if (!provider) return;
        const providerName = provider.name || 'Provider ' + (providerIdx + 1);
        if (!confirm(`Delete backup server ${backupURL} from ${providerName}?`)) return;

        const oldText = button ? button.innerHTML : '';
        if (button) {
            button.disabled = true;
            button.innerHTML = '<span class="spinner" style="width:14px;height:14px;"></span> Deleting...';
        }

        const updatedProviders = state.providers.map((item, idx) => idx === providerIdx
            ? {
                ...item,
                backup_urls: (item.backup_urls || []).filter(url => cleanUrl(String(url)) !== cleanUrl(backupURL))
            }
            : item
        );

        try {
            const res = await fetch('/admin/api/providers', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ providers: updatedProviders })
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);

            const providerKey = provider.id || providerName;
            delete state.backupTestResults[`${providerKey}|${cleanUrl(backupURL)}`];
            state.providers = data.providers || updatedProviders;
            renderProviders();
            await loadCategories();
            showToast('Backup server deleted successfully', 'success');
        } catch (e) {
            showToast('Error deleting backup server: ' + e.message, 'error');
        } finally {
            if (button && button.isConnected) {
                button.disabled = false;
                button.innerHTML = oldText;
            }
        }
    }

    async function saveAllProviders() {
        try {
            const res = await fetch('/admin/api/providers', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ providers: state.providers })
            });
            if (!res.ok) throw new Error('HTTP ' + res.status);
            const data = await res.json();
            showToast(data.message || 'Providers saved and synced successfully!', 'success');
            await loadProviders();
            await loadCategories();
        } catch (e) {
            showToast('Error saving providers: ' + e.message, 'error');
        }
    }

    async function testSingleProvider(idx) {
        const btn = document.getElementById(`testProvBtn-${idx}`);
        const oldText = btn ? btn.innerHTML : '';
        if (btn) {
            btn.disabled = true;
            btn.innerHTML = '<span class="spinner" style="width:14px;height:14px;"></span> Testing...';
        }

        const prov = state.providers[idx];
        try {
            const res = await fetch('/admin/api/providers/test', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ providers: [prov] })
            });
            const data = await res.json();
            if (data.providers && data.providers.length > 0) {
                const pRes = data.providers[0];
                const primary = (pRes.results && pRes.results.length > 0) ? pRes.results[0] : null;
                if (pRes.online) {
                    showToast(`Provider "${prov.name}" is Online! (${primary.categories_count} live categories)`, 'success');
                } else {
                    showToast(`Provider "${prov.name}" connection failed`, 'error');
                }
            }
        } catch (e) {
            showToast('Test failed: ' + e.message, 'error');
        } finally {
            if (btn) {
                btn.disabled = false;
                btn.innerHTML = oldText;
            }
        }
    }

    async function testModalProvider() {
        const btn = document.getElementById('modalTestBtn');
        const oldText = btn.innerHTML;
        btn.disabled = true;
        btn.innerHTML = '<span class="spinner" style="width:14px;height:14px;"></span> Testing...';

        const rawBackups = document.getElementById('modalBackupURLs').value;
        const backupURLs = rawBackups.split('\n').map(l => l.trim()).filter(l => l.length > 0);
        const tempProv = {
            id: 'temp_test',
            name: document.getElementById('modalProvName').value.trim() || 'Test Provider',
            enabled: true,
            xtream_base_url: document.getElementById('modalBaseURL').value.trim(),
            backup_urls: backupURLs,
            xtream_user: document.getElementById('modalUser').value.trim(),
            xtream_password: document.getElementById('modalPassword').value.trim(),
            referer: document.getElementById('modalReferer').value.trim(),
            user_agent: document.getElementById('modalUA').value.trim() || 'IPTVSmartersPro'
        };

        try {
            const res = await fetch('/admin/api/providers/test', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ providers: [tempProv] })
            });
            const data = await res.json();
            if (data.providers && data.providers.length > 0) {
                const r = data.providers[0];
                const primary = (r.results && r.results.length > 0) ? r.results[0] : null;
                if (r.online && primary) {
                    showToast(`Online! Latency: ${primary.latency_ms}ms, ${primary.categories_count} live categories`, 'success');
                } else {
                    showToast(`Connection failed: ${primary ? primary.message : 'Unknown error'}`, 'error');
                }
            }
        } catch (e) {
            showToast('Test request failed: ' + e.message, 'error');
        } finally {
            btn.disabled = false;
            btn.innerHTML = oldText;
        }
    }

    function getBackupProviderForTest(prov, idx) {
        const name = prov.name || 'Provider ' + (idx + 1);
        return {
            ...prov,
            name,
            xtream_base_url: prov.xtream_base_url || '',
            backup_urls: (prov.backup_urls || []).filter(url =>
                cleanUrl(String(url)) && cleanUrl(String(url)) !== cleanUrl(prov.xtream_base_url || '')
            )
        };
    }

    async function testProviderBackups(idx) {
        const prov = state.providers[idx];
        if (!prov) return;
        const provider = getBackupProviderForTest(prov, idx);
        if (provider.backup_urls.length === 0 && !cleanUrl(provider.xtream_base_url)) {
            showToast('No servers configured for this provider', 'info');
            return;
        }
        await runBackupTests([provider], document.getElementById(`testProviderBackupsBtn-${idx}`), false);
    }

    async function testAllProviders() {
        const providers = (state.providers || [])
            .map((prov, idx) => getBackupProviderForTest(prov, idx))
            .filter(prov => prov.backup_urls.length > 0 || cleanUrl(prov.xtream_base_url));
        await runBackupTests(providers, document.getElementById('testAllBtn'), true);
    }

    function renderBackupTestProgress() {
        const el = document.getElementById('backupTestProgress');
        if (!el) return;
        const st = state.backupTestState;
        if (!st.running) {
            el.style.display = 'none';
            el.innerHTML = '';
            return;
        }
        const pct = st.total > 0 ? Math.min(100, Math.round((st.completed / st.total) * 100)) : 0;
        const activeCount = st.testingKeys.size;
        el.style.display = 'block';
        el.innerHTML = `
            <div class="backup-test-progress-header">
                <div class="backup-test-progress-stats">
                    <span class="spinner" style="width:14px;height:14px;border-width:2px;"></span>
                    <strong>Testing in batches of 5</strong>
                    <span>${st.completed} / ${st.total} (${pct}%)</span>
                    <span class="badge badge-green">${st.online} Online</span>
                    <span class="badge badge-danger">${st.offline} Offline</span>
                    <span class="subtitle">${activeCount} active · ${st.queuedKeys.size} queued</span>
                </div>
                <button type="button" class="btn btn-danger btn-sm" onclick="stopBackupTests()">Stop</button>
            </div>
            <div class="backup-test-progress-track">
                <div class="backup-test-progress-fill" style="width:${pct}%;"></div>
            </div>
        `;
    }

    function stopBackupTests() {
        if (!state.backupTestState.running) return;
        state.backupTestState.cancelled = true;
        if (state.backupTestState.abortController) {
            state.backupTestState.abortController.abort();
        }
    }

    async function runBackupTests(providers, button, testAll) {
        if (state.backupTestState.running) {
            showToast('A backup test is already running', 'info');
            return;
        }
        if (!providers.length) {
            showToast('No provider servers configured to test', 'info');
            return;
        }

        const tasks = [];
        providers.forEach(provider => {
            const providerId = provider.id || provider.name;
            const seen = new Set();
            const primary = cleanUrl(provider.xtream_base_url || '');
            if (primary) {
                seen.add(primary);
                tasks.push({ provider, providerId, url: primary, key: `${providerId}|${primary}` });
            }
            (provider.backup_urls || []).forEach(rawUrl => {
                const u = cleanUrl(String(rawUrl));
                if (u && !seen.has(u)) {
                    seen.add(u);
                    tasks.push({ provider, providerId, url: u, key: `${providerId}|${u}` });
                }
            });
        });

        if (!tasks.length) {
            showToast('No server URLs available to test', 'info');
            return;
        }

        const testAllBtn = document.getElementById('testAllBtn');
        const oldTestAllHtml = testAllBtn ? testAllBtn.innerHTML : '';
        const buttonId = button ? button.id : '';
        const oldText = button ? button.innerHTML : '';
        if (testAllBtn) testAllBtn.disabled = true;
        if (button) {
            button.disabled = true;
            button.innerHTML = '<span class="spinner" style="width:15px;height:15px;"></span> Testing...';
        }

        const refreshedResults = testAll ? {} : { ...state.backupTestResults };
        const refreshedSort = testAll ? {} : { ...state.backupTestsRun };
        providers.forEach(provider => {
            const providerId = provider.id || provider.name;
            const prefix = `${providerId}|`;
            Object.keys(refreshedResults).forEach(key => {
                if (key.startsWith(prefix)) delete refreshedResults[key];
            });
            refreshedSort[providerId] = true;
        });
        state.backupTestResults = refreshedResults;
        state.backupTestsRun = refreshedSort;

        const abortController = new AbortController();
        state.backupTestState = {
            running: true,
            cancelled: false,
            abortController,
            total: tasks.length,
            completed: 0,
            online: 0,
            offline: 0,
            testingKeys: new Set(),
            queuedKeys: new Set(tasks.map(t => t.key))
        };

        renderBackupTestProgress();
        renderFailoverPool();

        const batchSize = 5;
        try {
            for (let i = 0; i < tasks.length; i += batchSize) {
                if (state.backupTestState.cancelled) break;
                const batch = tasks.slice(i, i + batchSize);

                batch.forEach(t => {
                    state.backupTestState.queuedKeys.delete(t.key);
                    state.backupTestState.testingKeys.add(t.key);
                });
                renderBackupTestProgress();
                renderFailoverPool();

                const byProvider = new Map();
                batch.forEach(t => {
                    if (!byProvider.has(t.providerId)) {
                        byProvider.set(t.providerId, {
                            ...t.provider,
                            xtream_base_url: '',
                            backup_urls: []
                        });
                    }
                    byProvider.get(t.providerId).backup_urls.push(t.url);
                });

                const res = await fetch('/admin/api/providers/test', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ providers: Array.from(byProvider.values()) }),
                    signal: abortController.signal
                });
                if (!res.ok) throw new Error('HTTP ' + res.status);
                const data = await res.json();
                if (!Array.isArray(data.providers)) throw new Error('Invalid test response');

                data.providers.forEach(provider => {
                    const providerId = provider.id || provider.name;
                    (provider.results || []).forEach(result => {
                        const resKey = `${providerId}|${cleanUrl(result.url)}`;
                        state.backupTestResults[resKey] = result;
                        state.backupTestState.completed++;
                        if (result.online) state.backupTestState.online++;
                        else state.backupTestState.offline++;
                    });
                });

                batch.forEach(t => state.backupTestState.testingKeys.delete(t.key));
                renderBackupTestProgress();
                renderFailoverPool();
            }

            if (state.backupTestState.cancelled) {
                showToast(`Test stopped (${state.backupTestState.completed}/${state.backupTestState.total} tested)`, 'info');
            } else if (state.backupTestState.online > 0) {
                showToast(`${state.backupTestState.online} of ${state.backupTestState.total} servers are online!`, 'success');
            } else {
                showToast('All selected servers failed to connect', 'error');
            }
        } catch (e) {
            if (e && e.name === 'AbortError') {
                showToast(`Test stopped (${state.backupTestState.completed}/${state.backupTestState.total} tested)`, 'info');
            } else {
                showToast('Error testing provider servers: ' + e.message, 'error');
            }
        } finally {
            state.backupTestState.running = false;
            state.backupTestState.cancelled = false;
            state.backupTestState.abortController = null;
            state.backupTestState.testingKeys.clear();
            state.backupTestState.queuedKeys.clear();
            renderBackupTestProgress();
            renderFailoverPool();

            if (testAllBtn) {
                testAllBtn.disabled = false;
                if (!buttonId || buttonId !== 'testAllBtn') testAllBtn.innerHTML = oldTestAllHtml;
            }
            const currentButton = buttonId ? document.getElementById(buttonId) : null;
            if (currentButton) {
                currentButton.disabled = false;
                currentButton.innerHTML = oldText;
            }
        }
    }

    function cleanUrl(u) {
        if (!u) return '';
        return u.replace(/\/+$/, '').toLowerCase();
    }

    async function joinServer(targetUrl, providerId) {
        if (!targetUrl) return;
        if (!confirm(`Switch active IPTV provider server to:\n${targetUrl}\n\nStreams and live channels will immediately route through this server.`)) {
            return;
        }

        showToast(`Switching active server to ${targetUrl}...`, 'info');
        try {
            const res = await fetch('/admin/api/provider/rotate', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ url: targetUrl, provider_id: providerId })
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || data.message || 'HTTP ' + res.status);

            showToast(data.message || `Switched server to ${targetUrl}`, 'success');
            await loadProviders();
            loadCategories();
        } catch (e) {
            showToast('Error switching server: ' + e.message, 'error');
        }
    }

    // =========================================================
    // 5. CATEGORY FILTERS (LIVE, VOD, SERIES)
    // =========================================================
    const UNICODE_MAP = {
        '⁰': '0', '¹': '1', '²': '2', '³': '3', '⁴': '4', '⁵': '5', '⁶': '6', '⁷': '7', '⁸': '8', '⁹': '9',
        'ᴬ': 'A', 'ᴮ': 'B', 'ᶜ': 'C', 'ᴰ': 'D', 'ᴱ': 'E', 'ᶠ': 'F', 'ᴳ': 'G', 'ᴴ': 'H', 'ᴵ': 'I', 'ᴶ': 'J',
        'ᴷ': 'K', 'ᴸ': 'L', 'ᴹ': 'M', 'ᴺ': 'N', 'ᴼ': 'O', 'ᴾ': 'P', 'ᴿ': 'R', 'ᵀ': 'T', 'ᵁ': 'U', 'ⱽ': 'V',
        'ᵂ': 'W', 'ᵃ': 'a', 'ᵇ': 'b', 'ᶜ': 'c', 'ᵈ': 'd', 'ᵉ': 'e', 'ᶠ': 'f', 'ᵍ': 'g', 'ʰ': 'h', 'ⁱ': 'i',
        'ʲ': 'j', 'ᵏ': 'k', 'ˡ': 'l', 'ᵐ': 'm', 'ⁿ': 'n', 'ᵒ': 'o', 'ᵖ': 'p', 'ʳ': 'r', 'ˢ': 's', 'ᵗ': 't',
        'ᵘ': 'u', 'ᵛ': 'v', 'ʷ': 'w', 'ˣ': 'x', 'ʸ': 'y', 'ᶻ': 'z', '·': ' ', '•': ' ', '★': '', '☆': ''
    };

    const GENRE_ICONS = {
        'SPORTS': '⚽', 'SPORT': '⚽', 'FOOTBALL': '⚽', 'SOCCER': '⚽',
        'MOVIES': '🎬', 'CINEMA': '🎬', 'FILMS': '🎬', 'FILM': '🎬',
        'SERIES': '🍿', 'SHOWS': '🍿',
        'NEWS': '📰',
        'KIDS': '👶', 'CHILDREN': '👶', 'ANIMATION': '👶',
        'DOC': '🦁', 'DOCUMENTARY': '🦁', 'DOCUMENTARIES': '🦁',
        'MUSIC': '🎵',
        '24/7': '⏰', '247': '⏰',
        'PPV': '🥊', 'VIP': '⭐', 'PREMIUM': '⭐',
        'ADULT': '🔞', 'XXX': '🔞', '18+': '🔞',
        'RADIO': '📻'
    };

    function getGroupIcon(groupName) {
        if (!groupName) return '';
        const upper = groupName.toUpperCase().trim();
        if (GENRE_ICONS[upper]) return GENRE_ICONS[upper];
        for (const [k, v] of Object.entries(GENRE_ICONS)) {
            if (upper.includes(k)) return v;
        }
        return '';
    }

    function extractCategoryGroup(rawName) {
        if (!rawName) return { original: '', normalized: '', group: 'GENERAL', cleanTitle: '', badges: [] };

        let norm = '';
        for (const ch of rawName) {
            norm += UNICODE_MAP[ch] !== undefined ? UNICODE_MAP[ch] : ch;
        }
        norm = norm.trim();

        let group = '';
        let title = norm;

        if (norm.toUpperCase() === 'MUSIC') {
            group = 'MUSIC';
            title = 'MUSIC';
        } else if (norm.includes('|')) {
            const parts = norm.split('|');
            const first = parts[0].trim();
            const rest = parts.slice(1).join('|').trim();
            if (first.length > 0 && first.length <= 30) {
                group = first.toUpperCase();
                title = rest || norm;
            }
        } else if (/^\[([^\]]{1,25})\]\s*(.*)$/.test(norm)) {
            const m = norm.match(/^\[([^\]]{1,25})\]\s*(.*)$/);
            group = m[1].trim().toUpperCase();
            title = m[2].trim() || norm;
        } else if (norm.includes(':') && !norm.startsWith('http')) {
            const parts = norm.split(':');
            const first = parts[0].trim();
            const rest = parts.slice(1).join(':').trim();
            if (first.length > 0 && first.length <= 25) {
                group = first.toUpperCase();
                title = rest || norm;
            }
        } else if (norm.includes(' - ')) {
            const parts = norm.split(' - ');
            const first = parts[0].trim();
            const rest = parts.slice(1).join(' - ').trim();
            if (first.length > 0 && first.length <= 20) {
                group = first.toUpperCase();
                title = rest || norm;
            }
        }

        if (!group) {
            group = 'GENERAL';
        }

        let cleanTitle = title.replace(/^[-:\|\s]+/, '').trim() || norm;

        const upper = norm.toUpperCase();
        const badges = [];
        if (upper.includes('4K') || upper.includes('3840') || upper.includes('UHD')) {
            badges.push({ text: '4K UHD', class: 'badge-4k' });
        }
        if (upper.includes('HEVC') || upper.includes('H.265') || upper.includes('H265')) {
            badges.push({ text: 'HEVC', class: 'badge-hevc' });
        }
        if (upper.includes('RAW') || upper.includes('60FPS') || upper.includes('50FPS')) {
            badges.push({ text: 'RAW 60FPS', class: 'badge-raw' });
        }
        if (upper.includes('DOLBY') || upper.includes('5.1') || upper.includes('ATMOS')) {
            badges.push({ text: 'DOLBY', class: 'badge-dolby' });
        }

        return {
            original: rawName,
            normalized: norm,
            group: group,
            cleanTitle: cleanTitle,
            badges: badges
        };
    }

    function sanitizeGroupId(groupName) {
        return (groupName || 'GENERAL').replace(/[^a-zA-Z0-9_-]/g, '_');
    }

    function normalizeMovieLanguageGroup(group, categoryTitle) {
        let tag = String(group || '').trim().toUpperCase().replace(/[_]+/g, ' ');
        let title = String(categoryTitle || '').trim().toUpperCase().replace(/\u00a0/g, ' ');
        // Provider movie categories are commonly named "VOD | FR - …";
        // the useful language tag is therefore in the title after the VOD prefix.
        if (['VOD', 'MOVIES', 'MOVIE', 'GENERAL'].includes(tag)) {
            const match = title.match(/^(MULTI[\s-]*LANG(?:UAGE)?|EN|ENG|ENGLISH|FR|FRE|FRENCH|DE|GER|GERMAN|IT|ITA|ITALIAN|ALB|ALBANIAN|SC|SCO|SCOTTISH|AR|ARABIC|IN|INDIAN|ADULT|XXX)(?=\s|[-|:]|$)/i);
            tag = match ? match[1].toUpperCase().replace(/[\s-]+/g, ' ') : '';
        }
        const aliases = {
            'MULTI LANG': 'Multi-Lang', 'MULTI-LANG': 'Multi-Lang', MULTILANG: 'Multi-Lang', 'MULTI LANGUAGE': 'Multi-Lang', MULTILINGUAL: 'Multi-Lang',
            EN: 'EN', ENG: 'EN', ENGLISH: 'EN', FR: 'FR', FRE: 'FR', FRENCH: 'FR', DE: 'DE', GER: 'DE', GERMAN: 'DE',
            IT: 'IT', ITA: 'IT', ITALIAN: 'IT', ALB: 'ALB', ALBANIAN: 'ALB', SC: 'SC', SCO: 'SC', SCOTTISH: 'SC',
            AR: 'AR', ARABIC: 'AR', IN: 'IN', INDIAN: 'IN', ADULT: 'Adult', XXX: 'Adult'
        };
        return aliases[tag] || 'Other';
    }

    function normalizeSeriesLanguageGroup(group, categoryTitle) {
        let tag = String(group || '').trim().toUpperCase();
        const title = String(categoryTitle || '').trim().toUpperCase().replace(/\u00a0/g, ' ');
        if (/^CA\s*[-|:]\s*(?:QU[ÉE]B[ÉE]COIS|FRENCH CANADIAN)/i.test(title)) return 'FR';
        if (['SRS', 'SERIES', 'GENERAL'].includes(tag)) {
            const match = title.match(/^(MULTI[\s-]*LANG(?:UAGE)?|FR|FRE|FRENCH|EN|ENG|ENGLISH)(?=\s|[-|:]|$)/i);
            tag = match ? match[1].toUpperCase().replace(/[\s-]+/g, ' ') : '';
        }
        if (/^MULTI[\s-]*LANG/.test(tag)) return 'Multi-Lang';
        if (['FR', 'FRE', 'FRENCH'].includes(tag)) return 'FR';
        if (['EN', 'ENG', 'ENGLISH'].includes(tag)) return 'EN';
        return 'Other';
    }

    let hasUnsavedCategoryFilters = false;

    function markCategoryDirty(isDirty) {
        hasUnsavedCategoryFilters = !!isDirty;
        const stickyBar = document.getElementById('stickySaveBar');
        if (stickyBar) {
            stickyBar.classList.toggle('visible', hasUnsavedCategoryFilters);
        }
    }

    function updateCategoryCountBadge(type) {
        const total = state[type] ? state[type].length : 0;
        const checkboxes = document.querySelectorAll(`.${type}-cb`);
        let checkedCount = 0;
        if (checkboxes.length > 0) {
            checkedCount = Array.from(checkboxes).filter(cb => cb.checked).length;
        } else if (state[type]) {
            checkedCount = state[type].filter(item => isSelected(type, item.category_name)).length;
        }
        const badge = document.getElementById(`${type}Badge`);
        if (badge) {
            badge.innerText = `${checkedCount} / ${total}`;
            badge.title = `${checkedCount} of ${total} categories enabled`;
        }
    }

    function updateGroupRatioBadge(type, cleanGroupId) {
        const ratioEl = document.getElementById(`groupRatio_${type}_${cleanGroupId}`);
        if (!ratioEl) return;
        const checkboxes = document.querySelectorAll(`#groupSec_${type}_${cleanGroupId} .${type}-cb, .cb-group-${cleanGroupId}`);
        const total = checkboxes.length;
        const checked = Array.from(checkboxes).filter(cb => cb.checked).length;
        ratioEl.innerText = `${checked}/${total}`;
    }

    function discardCategoryChanges() {
        renderList('live');
        renderList('vod');
        renderList('series');
        markCategoryDirty(false);
        showToast('Category filter changes discarded', 'info');
    }

    async function loadCategories(forceRefresh = false) {
        updateStatusBadge('loading', 'Loading categories...');
        setCategoryLoading(true);

        try {
            const url = forceRefresh ? '/admin/api/categories?refresh=1' : '/admin/api/categories';
            const res = await fetch(url);
            if (!res.ok) throw new Error('HTTP ' + res.status);
            const data = await res.json();

            if (data.warning || (data.warnings && data.warnings.length > 0)) {
                const msg = data.warning || data.warnings.join('; ');
                document.getElementById('providerAlertMsg').innerText = msg;
                document.getElementById('providerAlert').style.display = 'flex';
            } else {
                document.getElementById('providerAlert').style.display = 'none';
                updateStatusBadge('online', 'Connected');
            }

            state.live = data.live || [];
            state.vod = data.vod || [];
            state.series = data.series || [];
            state.filters = data.filters || state.filters;
            state.renderedTabs = { live: false, vod: false, series: false };

            ['live', 'vod', 'series'].forEach(type => {
                if (state.currentTab === type) {
                    renderList(type);
                    state.renderedTabs[type] = true;
                } else {
                    updateCategoryCountBadge(type);
                }
            });

            if (state.currentTab === 'live') {
                renderEPGProviderTVGuide();
                loadCustomMusicChannels();
                state.customMusicLoaded = true;
            }
            markCategoryDirty(false);
        } catch (e) {
            document.getElementById('providerAlertMsg').innerText = 'Error loading categories: ' + e.message;
            document.getElementById('providerAlert').style.display = 'flex';
            updateStatusBadge('error', 'Disconnected');
        } finally {
            setCategoryLoading(false);
        }
    }

    function setCategoryLoading(isLoading) {
        ['live', 'vod', 'series'].forEach(type => {
            const loadingElem = document.getElementById(`${type}Loading`);
            const listElem = document.getElementById(`${type}List`);
            if (loadingElem && listElem) {
                loadingElem.style.display = isLoading ? 'block' : 'none';
                listElem.style.display = isLoading ? 'none' : (state.viewMode[type] === 'flat' ? 'grid' : 'block');
            }
        });
    }

    function isSelected(type, name) {
        const key = `allowed_${type}_categories`;
        const filters = state.filters[key] || [];
        if (filters.length === 0) return true;
        const nameUpper = name.toUpperCase();
        for (const f of filters) {
            const fUpper = f.toUpperCase();
            if (nameUpper.startsWith(fUpper) || nameUpper === fUpper) return true;
            if (nameUpper.startsWith('[') && nameUpper.includes(']')) {
                const stripped = nameUpper.substring(nameUpper.indexOf(']') + 1).trim();
                if (stripped.startsWith(fUpper) || stripped === fUpper) return true;
            }
        }
        return false;
    }

    function renderList(type) {
        const list = document.getElementById(`${type}List`);
        const items = state[type];
        const groupNav = document.getElementById(`${type}GroupNavWrapper`);
        const pillsContainer = document.getElementById(`${type}GroupPills`);
        const isGrouped = state.viewMode[type] !== 'flat';

        if (!items || items.length === 0) {
            list.innerHTML = `<div style="grid-column: 1 / -1; padding: 2.5rem; text-align: center; color: var(--text-secondary);">No categories available. Please check provider settings.</div>`;
            if (groupNav) groupNav.style.display = 'none';
            updateCategoryCountBadge(type);
            return;
        }

        if (groupNav) groupNav.style.display = 'block';

        const groupsMap = {};
        items.forEach((item, index) => {
            const parsed = extractCategoryGroup(item.category_name);
            if (type === 'vod') parsed.group = normalizeMovieLanguageGroup(parsed.group, parsed.cleanTitle);
            if (type === 'series') parsed.group = normalizeSeriesLanguageGroup(parsed.group, parsed.cleanTitle);
            const checked = isSelected(type, item.category_name);
            if (!groupsMap[parsed.group]) {
                groupsMap[parsed.group] = [];
            }
            groupsMap[parsed.group].push({ item, index, parsed, checked });
        });

        const groupKeys = Object.keys(groupsMap).sort((a, b) => groupsMap[b].length - groupsMap[a].length);

        let activeGroup = (state.activeGroupFilter && state.activeGroupFilter[type]) || 'ALL';
        if (activeGroup !== 'ALL' && !groupsMap[activeGroup]) {
            activeGroup = 'ALL';
            if (!state.activeGroupFilter) state.activeGroupFilter = {};
            state.activeGroupFilter[type] = activeGroup;
        }

        const isAll = (activeGroup === 'ALL');

        let pillsHtml = `
            <button type="button" class="group-pill ${isAll ? 'active' : ''}" data-group="ALL" onclick="filterByGroup('${type}', 'ALL')">
                ${icon('globe', 13)}
                <span>ALL GROUPS</span>
                <span class="group-pill-count">${items.length}</span>
            </button>
        `;
        groupKeys.forEach(gName => {
            const count = groupsMap[gName].length;
            const gIcon = getGroupIcon(gName);
            const isActive = !isAll && (activeGroup.toUpperCase() === gName.toUpperCase());
            const iconPart = gIcon ? `<span>${gIcon}</span> ` : '';
            pillsHtml += `
                <button type="button" class="group-pill ${isActive ? 'active' : ''}" data-group="${escapeHtml(gName)}" onclick="filterByGroup('${type}', '${escapeJs(gName)}')">
                    <span>${iconPart}${escapeHtml(gName)}</span>
                    <span class="group-pill-count">${count}</span>
                </button>
            `;
        });
        if (pillsContainer) pillsContainer.innerHTML = pillsHtml;

        list.className = 'list-container ' + (isGrouped ? 'grouped-mode' : 'flat-mode');

        if (isGrouped) {
            let groupsHtml = '';
            groupKeys.forEach(gName => {
                const groupItems = groupsMap[gName];
                const cleanId = sanitizeGroupId(gName);
                const gIcon = getGroupIcon(gName);
                const displayIcon = gIcon ? `<span class="group-header-icon">${gIcon}</span>` : icon('tv', 15, 'icon-accent');
                if (!state.collapsedGroups[type]) state.collapsedGroups[type] = {};
                if (!Object.prototype.hasOwnProperty.call(state.collapsedGroups[type], cleanId)) {
                    state.collapsedGroups[type][cleanId] = true;
                }
                const isCollapsed = !!state.collapsedGroups[type][cleanId];
                const checkedCount = groupItems.filter(gi => gi.checked).length;
                const isHiddenByPill = !isAll && (activeGroup.toUpperCase() !== gName.toUpperCase());

                const renderGroupCard = (gi, titleOverride) => {
                    let badgesHtml = '';
                    gi.parsed.badges.forEach(b => {
                        badgesHtml += `<span class="cat-badge ${b.class}">${b.text}</span>`;
                    });
                    const title = titleOverride || gi.parsed.cleanTitle || gi.item.category_name;

                    const canBrowse = (type === 'vod' || type === 'series');
                    const cardClick = canBrowse
                        ? `browseCategoryCatalog('${type}', '${escapeHtml(String(gi.item.category_id || ''))}', '${escapeHtml(gi.item.category_name)}', ${gi.index})`
                        : `toggleItem('${type}', ${gi.index}, '${cleanId}')`;
                    const isBrowsing = canBrowse && state.browsingCatalog && state.browsingCatalog[type] && state.browsingCatalog[type].categoryId === String(gi.item.category_id || '');

                    return `
                        <div class="category-item ${gi.checked ? 'is-checked' : ''} ${isBrowsing ? 'is-browsing' : ''}" id="catItem_${type}_${gi.index}" data-name="${escapeHtml(gi.parsed.normalized.toLowerCase())}" data-group="${escapeHtml(gName.toLowerCase())}" onclick="${cardClick}">
                            <div class="category-item-main">
                                <label class="cat-toggle-switch" onclick="event.stopPropagation()" title="Enable / disable this category">
                                    <input type="checkbox" id="${type}-${gi.index}" value="${escapeHtml(itemNameForAttr(gi.item.category_name))}" ${gi.checked ? 'checked' : ''} class="${type}-cb cb-group-${cleanId}" onchange="onCheckboxClick('${type}', ${gi.index}, '${cleanId}')">
                                    <span class="cat-toggle-slider"></span>
                                </label>
                                <span class="cat-title-label" title="${escapeHtml(gi.item.category_name)}">${escapeHtml(title)}</span>
                            </div>
                            ${badgesHtml ? `<div class="cat-badges">${badgesHtml}</div>` : ''}
                        </div>
                    `;
                };

                let cardsHtml = '';
                if (type === 'live' && ['EU', 'AM'].includes(gName.toUpperCase())) {
                    const isAmericanGroup = gName.toUpperCase() === 'AM';
                    const subgroupPrefixes = isAmericanGroup
                        ? ['CA', 'USA', 'BR']
                        : ['FR', 'ES', 'NL', 'IT', 'UK', 'PT', 'DE', 'GR', 'PL', 'SE', 'NO', 'SWISS', 'DK', 'FI', 'IS', 'ALB', 'EXYU'];
                    const subgroupLabels = isAmericanGroup ? {
                        CA: 'CA - Canada',
                        USA: 'USA - United States',
                        BR: 'BR - Brazil'
                    } : {
                        FR: 'FR - France',
                        ES: 'ES - Spain',
                        NL: 'NL - Netherlands',
                        IT: 'IT - Italy',
                        UK: 'UK - United Kingdom',
                        PT: 'PT - Portugal',
                        DE: 'DE - Germany',
                        GR: 'GR - Greece',
                        PL: 'PL - Poland',
                        SE: 'SE - Sweden',
                        NO: 'NO - Norway',
                        SWISS: 'SWISS - Switzerland',
                        DK: 'DK - Denmark',
                        FI: 'FI - Finland',
                        IS: 'IS - Iceland',
                        ALB: 'ALB - Albania',
                        EXYU: 'EXYU - Ex-Yougoslavie'
                    };
                    const subgroupItems = new Set();
                    const renderSubgroup = (subgroupName, items, stripPrefix) => {
                        if (!items.length) return '';
                        const subgroupLabel = subgroupLabels[subgroupName] || subgroupName;
                        const subgroupKey = `${type}-${cleanId}-${subgroupName}`;
                        const checkedCount = items.filter(gi => gi.checked).length;
                        if (!Object.prototype.hasOwnProperty.call(state.collapsedSubgroups, subgroupKey)) {
                            state.collapsedSubgroups[subgroupKey] = checkedCount === 0 || checkedCount === items.length;
                        }
                        const isSubgroupCollapsed = !!state.collapsedSubgroups[subgroupKey];
                        const allChecked = checkedCount === items.length;
                        const titlePattern = stripPrefix ? new RegExp(`^${subgroupName}\\s*\\|\\s*`, 'i') : null;
                        return `
                            <div class="category-subgroup-section ${isSubgroupCollapsed ? 'collapsed' : ''}" id="subgroupSec_${subgroupKey}">
                                <div class="category-subgroup-header">
                                    <input type="checkbox" class="category-subgroup-select" aria-label="Select all ${subgroupLabel} categories" title="Select or clear all ${subgroupLabel} categories" ${allChecked ? 'checked' : ''} onclick="event.stopPropagation(); selectSubgroup('${type}', '${cleanId}', '${subgroupKey}', this.checked)">
                                    <span>${subgroupLabel}</span>
                                    <span class="group-header-badge" id="subgroupCount_${subgroupKey}">${checkedCount} / ${items.length}</span>
                                    <button type="button" class="category-subgroup-details" aria-expanded="${!isSubgroupCollapsed}" onclick="event.stopPropagation(); toggleSubgroupCollapse('${subgroupKey}')">
                                        <span>Details</span>${icon('chevron-down', 14)}
                                    </button>
                                </div>
                                <div class="category-subgroup-content">
                                    <div class="category-subgroup-grid">
                                        ${items.map(gi => renderGroupCard(gi, titlePattern ? gi.parsed.cleanTitle.replace(titlePattern, '') : undefined)).join('')}
                                    </div>
                                </div>
                            </div>
                        `;
                    };
                    subgroupPrefixes.forEach(prefix => {
                        const prefixPattern = new RegExp(`^${prefix}\\s*\\|`, 'i');
                        const prefixItems = groupItems.filter(gi => prefixPattern.test(gi.parsed.cleanTitle || ''));
                        if (!prefixItems.length) return;
                        prefixItems.forEach(gi => subgroupItems.add(gi));
                        cardsHtml += renderSubgroup(prefix, prefixItems, true);
                    });
                    const otherItems = groupItems.filter(gi => !subgroupItems.has(gi));
                    cardsHtml += renderSubgroup('OTHERS', otherItems, false);
                } else {
                    cardsHtml = groupItems.map(gi => renderGroupCard(gi)).join('');
                }

                groupsHtml += `
                    <div class="category-group-section ${isCollapsed ? 'collapsed' : ''}" id="groupSec_${type}_${cleanId}" data-group-name="${escapeHtml(gName.toLowerCase())}" style="${isHiddenByPill ? 'display:none;' : 'display:block;'}">
                        <div class="category-group-header" onclick="toggleGroupCollapse('${type}', '${cleanId}')">
                            <div class="group-header-left">
                                <span class="group-toggle-arrow">${icon('chevron-down', 14)}</span>
                                ${displayIcon}
                                <span class="group-header-name">${escapeHtml(gName)}</span>
                                <span class="group-header-badge">${groupItems.length} ${type === 'live' ? 'channels' : (groupItems.length === 1 ? 'category' : 'categories')}</span>
                                <span class="group-header-ratio" id="groupRatio_${type}_${cleanId}">${checkedCount} / ${groupItems.length}</span>
                            </div>
                            <div class="group-header-actions" onclick="event.stopPropagation()">
                                <button type="button" class="btn-group-action" onclick="selectGroup('${type}', '${cleanId}', true)" title="Select all ${escapeHtml(gName)} channels">Select Group</button>
                                <button type="button" class="btn-group-action" onclick="selectGroup('${type}', '${cleanId}', false)" title="Clear all ${escapeHtml(gName)} channels">Clear Group</button>
                            </div>
                        </div>
                        <div class="category-group-grid" id="groupGrid_${type}_${cleanId}">
                            ${cardsHtml}
                        </div>
                    </div>
                `;
            });
            list.innerHTML = groupsHtml;
            list.querySelectorAll('.category-subgroup-section').forEach(updateSubgroupSelectionControl);
        } else {
            let flatHtml = '';
            items.forEach((item, index) => {
                const parsed = extractCategoryGroup(item.category_name);
                const checked = isSelected(type, item.category_name);
                const cleanId = sanitizeGroupId(parsed.group);
                const isHiddenByPill = !isAll && (activeGroup.toUpperCase() !== parsed.group.toUpperCase());

                let badgesHtml = `<span class="cat-badge badge-prefix">${escapeHtml(parsed.group)}</span>`;
                parsed.badges.forEach(b => {
                    badgesHtml += `<span class="cat-badge ${b.class}">${b.text}</span>`;
                });

                const canBrowse = (type === 'vod' || type === 'series');
                const cardClick = canBrowse
                    ? `browseCategoryCatalog('${type}', '${escapeHtml(String(item.category_id || ''))}', '${escapeHtml(item.category_name)}', ${index})`
                    : `toggleItem('${type}', ${index}, '${cleanId}')`;
                const isBrowsing = canBrowse && state.browsingCatalog && state.browsingCatalog[type] && state.browsingCatalog[type].categoryId === String(item.category_id || '');

                flatHtml += `
                    <div class="category-item ${checked ? 'is-checked' : ''} ${isBrowsing ? 'is-browsing' : ''}" id="catItem_${type}_${index}" data-name="${escapeHtml(parsed.normalized.toLowerCase())}" data-group="${escapeHtml(parsed.group.toLowerCase())}" style="${isHiddenByPill ? 'display:none;' : 'display:flex;'}" onclick="${cardClick}">
                        <div class="category-item-main">
                            <label class="cat-toggle-switch" onclick="event.stopPropagation()" title="Activer / désactiver cette catégorie">
                                <input type="checkbox" id="${type}-${index}" value="${escapeHtml(item.category_name)}" ${checked ? 'checked' : ''} class="${type}-cb cb-group-${cleanId}" onchange="onCheckboxClick('${type}', ${index}, '${cleanId}')">
                                <span class="cat-toggle-slider"></span>
                            </label>
                            <span class="cat-title-label" title="${escapeHtml(item.category_name)}">${escapeHtml(parsed.cleanTitle || item.category_name)}</span>
                        </div>
                        ${badgesHtml ? `<div class="cat-badges">${badgesHtml}</div>` : ''}
                    </div>
                `;
            });
            list.innerHTML = flatHtml;
        }

        updateCategoryCountBadge(type);
    }

    function toggleItem(type, index, cleanGroupId) {
        const cb = document.getElementById(`${type}-${index}`);
        const card = document.getElementById(`catItem_${type}_${index}`);
        if (cb) {
            cb.checked = !cb.checked;
            if (card) card.classList.toggle('is-checked', cb.checked);
            const subgroup = card && card.closest('.category-subgroup-section');
            if (subgroup) {
                updateSubgroupSelectionControl(subgroup);
                const checkboxes = subgroup.querySelectorAll('.category-item input[type="checkbox"]');
                const checkedCount = subgroup.querySelectorAll('.category-item input[type="checkbox"]:checked').length;
                setSubgroupCollapsed(subgroup, checkedCount === 0 || checkedCount === checkboxes.length);
            }
            if (cleanGroupId) updateGroupRatioBadge(type, cleanGroupId);
            updateCategoryCountBadge(type);
            markCategoryDirty(true);
            if (type === 'live') queueEPGProviderTVGuideRender();
        }
    }

    function onCheckboxClick(type, index, cleanGroupId) {
        const cb = document.getElementById(`${type}-${index}`);
        const card = document.getElementById(`catItem_${type}_${index}`);
        if (cb && card) {
            card.classList.toggle('is-checked', cb.checked);
        }
        if (cleanGroupId) updateGroupRatioBadge(type, cleanGroupId);
        if (card) {
            const subgroup = card.closest('.category-subgroup-section');
            if (subgroup) {
                updateSubgroupSelectionControl(subgroup);
                const checkboxes = subgroup.querySelectorAll('.category-item input[type="checkbox"]');
                const checkedCount = subgroup.querySelectorAll('.category-item input[type="checkbox"]:checked').length;
                setSubgroupCollapsed(subgroup, checkedCount === 0 || checkedCount === checkboxes.length);
            }
        }
        updateCategoryCountBadge(type);
        markCategoryDirty(true);
        if (type === 'live') queueEPGProviderTVGuideRender();
    }

    function itemNameForAttr(val) {
        return String(val == null ? '' : val);
    }

    async function browseCategoryCatalog(type, categoryId, categoryName, index) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        if (!panel || !categoryId) return;

        if (!state.browsingCatalog) state.browsingCatalog = {};
        state.browsingCatalog[type] = { categoryId: String(categoryId), categoryName, items: [], search: '' };

        const listEl = document.getElementById(`${type}List`);
        if (listEl) listEl.classList.add('has-browsing');
        document.querySelectorAll(`#${type}List .category-item.is-browsing`).forEach(el => el.classList.remove('is-browsing'));
        const activeCard = document.getElementById(`catItem_${type}_${index}`);
        if (activeCard) activeCard.classList.add('is-browsing');

        panel.style.display = 'block';
        panel.innerHTML = `
            <div class="netflix-catalog-header">
                <div class="netflix-catalog-title-wrap">
                    <span class="netflix-catalog-title">${escapeHtml(categoryName)}</span>
                </div>
                <div class="netflix-catalog-actions">
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
            </div>
            <div class="loading-state" style="padding: 32px 0;"><span class="spinner"></span> Loading posters...</div>
        `;
        panel.scrollIntoView({ behavior: 'smooth', block: 'nearest' });

        try {
            const res = await fetch(`/admin/api/categories/items?type=${encodeURIComponent(type)}&category_id=${encodeURIComponent(categoryId)}`);
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            if (!state.browsingCatalog[type] || state.browsingCatalog[type].categoryId !== String(categoryId)) return;
            state.browsingCatalog[type].items = Array.isArray(data.items) ? data.items : [];
            renderNetflixCatalogPanel(type);
        } catch (err) {
            panel.innerHTML = `
                <div class="netflix-catalog-header">
                    <div class="netflix-catalog-title-wrap">
                        <span class="netflix-catalog-title">${escapeHtml(categoryName)}</span>
                    </div>
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
                <div class="help-text" style="padding: 18px 0;">Unable to load list: ${escapeHtml(err.message || 'error')}</div>
            `;
        }
    }

    function extractItemGenres(genreStr) {
        if (!genreStr) return [];
        return String(genreStr)
            .split(/[,;|/]+/)
            .map(g => g.trim())
            .filter(Boolean);
    }

    function buildNetflixGenreSelectHtml(items, selectedGenre) {
        const counts = new Map();
        (items || []).forEach(it => {
            extractItemGenres(it.genre).forEach(g => {
                counts.set(g, (counts.get(g) || 0) + 1);
            });
        });
        const sortedGenres = Array.from(counts.entries()).sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
        const total = (items || []).length;
        let options = `<option value="ALL" ${!selectedGenre || selectedGenre === 'ALL' ? 'selected' : ''}>All Genres (${total})</option>`;
        sortedGenres.forEach(([genre, count]) => {
            const sel = selectedGenre === genre ? 'selected' : '';
            options += `<option value="${escapeHtml(genre)}" ${sel}>${escapeHtml(genre)} (${count})</option>`;
        });
        return `<select class="netflix-catalog-select" aria-label="Filter by genre" onchange="onNetflixGenreSelect(this)">${options}</select>`;
    }

    function onNetflixGenreSelect(selectEl) {
        if (!selectEl) return;
        const panel = selectEl.closest('.netflix-catalog-panel');
        if (!panel) return;
        const type = panel.id === 'vodCatalogPanel' ? 'vod' : 'series';
        if (!state.browsingCatalog || !state.browsingCatalog[type]) return;
        state.browsingCatalog[type].selectedGenre = selectEl.value || 'ALL';
        renderNetflixCatalogPanel(type);
    }

    function getNetflixGridCols() {
        const w = window.innerWidth || 1400;
        if (w <= 520) return 2;
        if (w <= 800) return 3;
        if (w <= 1200) return 4;
        return 6;
    }

    function buildNetflixPosterCardsHtml(filtered, heroHtml, selectedId) {
        if (!filtered.length) {
            return `<div class="help-text" style="grid-column: 1 / -1; padding: 20px 0;">No titles found for this genre in this category.</div>`;
        }
        const cols = getNetflixGridCols();
        const selIdx = (heroHtml && selectedId)
            ? filtered.findIndex(it => String(it.id) === String(selectedId))
            : -1;
        const insertBeforeIdx = selIdx >= 0 ? Math.floor(selIdx / cols) * cols : -1;

        return filtered.map((it, idx) => {
            const prefixHero = (idx === insertBeforeIdx && heroHtml) ? heroHtml : '';
            const isSelected = selectedId && String(it.id) === String(selectedId);
            const posterUrl = it.poster ? `/admin/api/media-proxy?url=${encodeURIComponent(it.poster)}` : '';
            const genres = extractItemGenres(it.genre);
            const genreBadge = genres.length ? genres.slice(0, 2).join(' · ') : '';
            const metaLine = genreBadge || it.category || '';
            return `${prefixHero}
                <div class="netflix-poster-card ${isSelected ? 'is-selected-poster' : ''}" onclick="selectNetflixPosterItem('${escapeHtml(it._type || '')}', '${escapeHtml(String(it.id))}')" title="${escapeHtml(it.title || '')}">
                    <div class="netflix-poster-thumb">
                        ${posterUrl
                            ? `<img src="${posterUrl}" alt="${escapeHtml(it.title || '')}" loading="lazy" onerror="this.style.display='none';this.nextElementSibling.style.display='flex';"><div class="netflix-poster-fallback" style="display:none;">${escapeHtml(it.title || 'No image')}</div>`
                            : `<div class="netflix-poster-fallback">${escapeHtml(it.title || 'No image')}</div>`}
                        ${it.rating ? `<span class="netflix-poster-rating">★ ${escapeHtml(it.rating)}</span>` : ''}
                        ${it.year ? `<span class="netflix-poster-year">${escapeHtml(it.year)}</span>` : ''}
                    </div>
                    <div class="netflix-poster-meta">
                        <div class="netflix-poster-title">${escapeHtml(it.title || '')}</div>
                        ${metaLine ? `<div class="netflix-poster-genre">${escapeHtml(metaLine)}</div>` : '<div class="netflix-poster-genre netflix-poster-genre-empty">Genre not specified</div>'}
                    </div>
                </div>
            `;
        }).join('');
    }

    function buildNetflixGroupedCatalogHtml(filtered, type, heroHtml, selectedId) {
        if (!filtered.length) {
            return `<div class="netflix-poster-grid"><div class="help-text" style="grid-column: 1 / -1; padding: 20px 0;">No titles found for this genre in this category.</div></div>`;
        }
        const groups = new Map();
        filtered.forEach(it => {
            const parsed = extractCategoryGroup(it.category || '');
            let groupName = parsed.group || 'Other';
            if (type === 'vod') groupName = normalizeMovieLanguageGroup(groupName, parsed.cleanTitle);
            if (type === 'series') groupName = normalizeSeriesLanguageGroup(groupName, parsed.cleanTitle);
            if (!groups.has(groupName)) groups.set(groupName, []);
            groups.get(groupName).push(it);
        });
        let html = '';
        groups.forEach((catItems, groupName) => {
            catItems.sort((a, b) => (a.title || '').localeCompare(b.title || ''));
            const hasSelected = Boolean(selectedId && catItems.some(it => String(it.id) === String(selectedId)));
            html += `
                <div class="netflix-category-section">
                    <div class="netflix-category-section-header">
                        <span class="netflix-category-section-name">${escapeHtml(groupName)}</span>
                        <span class="netflix-category-section-count">${catItems.length}</span>
                    </div>
                    <div class="netflix-poster-grid">
                        ${buildNetflixPosterCardsHtml(catItems, hasSelected ? heroHtml : '', selectedId)}
                    </div>
                </div>
            `;
        });
        return html;
    }

    function renderNetflixCatalogPanel(type) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!panel || !info) return;

        const items = (info.items || []).map(it => Object.assign({}, it, { _type: type }));
        const selectedGenre = info.selectedGenre || 'ALL';
        const searchEl = document.getElementById(`${type}SearchInput`);
        const searchQuery = searchEl ? searchEl.value.trim().toLowerCase() : '';
        const filtered = items.filter(it => {
            if (selectedGenre !== 'ALL' && !extractItemGenres(it.genre).includes(selectedGenre)) {
                return false;
            }
            if (!info.isGlobalSearch && searchQuery && !(it.title || '').toLowerCase().includes(searchQuery)) {
                return false;
            }
            return true;
        });

        const selectedId = info.selectedDetail ? info.selectedDetail.id : '';
        const heroHtml = buildNetflixHeroHtml(type, info.selectedDetail);
        const bodyHtml = info.isGlobalSearch
            ? buildNetflixGroupedCatalogHtml(filtered, type, heroHtml, selectedId)
            : `<div class="netflix-poster-grid">${buildNetflixPosterCardsHtml(filtered, heroHtml, selectedId)}</div>`;

        panel.innerHTML = `
            <div class="netflix-catalog-header">
                <div class="netflix-catalog-title-wrap">
                    <span class="netflix-catalog-title">${escapeHtml(info.categoryName)}</span>
                    <span class="netflix-catalog-count">${filtered.length} ${type === 'vod' ? 'movies' : 'series'}</span>
                </div>
                <div class="netflix-catalog-actions">
                    ${buildNetflixGenreSelectHtml(items, selectedGenre)}
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
            </div>
            ${bodyHtml}
        `;
    }

    function buildNetflixHeroHtml(type, detail) {
        if (!detail) return '';
        const bgUrl = detail.backdrop || detail.poster
            ? `/admin/api/media-proxy?url=${encodeURIComponent(detail.backdrop || detail.poster)}`
            : '';
        const bgStyle = bgUrl ? `background-image: url('${bgUrl}');` : '';

        if (detail.playerMode === 'preview' && detail.playUrl) {
            return `
                <div class="netflix-hero-banner">
                    <div class="netflix-hero-player-wrap">
                        <div class="netflix-hero-player-bar">
                            <span style="font-weight:700; color:#fff;">▶ Preview : ${escapeHtml(detail.title || '')}</span>
                            <div style="display:flex; gap:8px;">
                                <button type="button" class="btn btn-secondary btn-sm" onclick="setNetflixHeroMode('${type}', 'info')">← Back to banner</button>
                                <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixHero('${type}')">✕</button>
                            </div>
                        </div>
                        <video src="${escapeHtml(detail.playUrl)}" controls autoplay playsinline></video>
                    </div>
                </div>
            `;
        }

        if (detail.playerMode === 'trailer' && detail.youtube_trailer) {
            const ytId = extractYouTubeID(detail.youtube_trailer);
            if (ytId) {
                return `
                    <div class="netflix-hero-banner">
                        <div class="netflix-hero-player-wrap">
                            <div class="netflix-hero-player-bar">
                                <span style="font-weight:700; color:#fff;">🎬 Trailer : ${escapeHtml(detail.title || '')}</span>
                                <div style="display:flex; gap:8px;">
                                    <button type="button" class="btn btn-secondary btn-sm" onclick="setNetflixHeroMode('${type}', 'info')">← Back to banner</button>
                                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixHero('${type}')">✕</button>
                                </div>
                            </div>
                            <iframe src="https://www.youtube.com/embed/${encodeURIComponent(ytId)}?autoplay=1&rel=0" allow="autoplay; encrypted-media; fullscreen" allowfullscreen></iframe>
                        </div>
                    </div>
                `;
            }
        }

        const episodes = Array.isArray(detail.episodes) ? detail.episodes : [];
        const seasonCounts = new Map();
        episodes.forEach(ep => {
            const s = String(ep.season || '1');
            seasonCounts.set(s, (seasonCounts.get(s) || 0) + 1);
        });
        const seasonCount = seasonCounts.size;

        const metaParts = [type === 'vod' ? 'Movie' : 'Series'];
        if (detail.genre) metaParts.push(detail.genre);
        if (detail.year) metaParts.push(detail.year);
        if (type === 'vod' && detail.duration) metaParts.push(detail.duration);

        let seasonsLineHtml = '';
        if (type === 'series' && seasonCount > 0) {
            seasonsLineHtml = `<div class="netflix-hero-seasons">${seasonCount} ${seasonCount > 1 ? 'seasons' : 'season'} · ${episodes.length} ${episodes.length > 1 ? 'episodes' : 'episode'}</div>`;
        }

        const hasTrailer = Boolean(extractYouTubeID(detail.youtube_trailer));
        const netflixSearchUrl = `https://www.netflix.com/search?q=${encodeURIComponent(detail.title || '')}`;

        return `
            <div class="netflix-hero-banner" style="${bgStyle}">
                <div class="netflix-hero-overlay"></div>
                <button type="button" class="netflix-hero-close" onclick="closeNetflixHero('${type}')" title="Close">✕</button>
                <div class="netflix-hero-content">
                    <div class="netflix-hero-kicker">${type === 'vod' ? 'MOVIE' : 'SERIES'} ${detail.loading ? '· Loading details...' : ''}</div>
                    <div class="netflix-hero-title">${escapeHtml(detail.title || '')}</div>
                    <div class="netflix-hero-meta">
                        <span>${escapeHtml(metaParts.join(' · '))}</span>
                        ${detail.rating ? `<span class="netflix-hero-rating">★ ${escapeHtml(detail.rating)}</span>` : ''}
                    </div>
                    ${seasonsLineHtml}
                    ${detail.plot ? `<div class="netflix-hero-plot">${escapeHtml(detail.plot)}</div>` : ''}
                    ${(detail.cast || detail.director) ? `<div class="netflix-hero-credits">${detail.director ? `Director: ${escapeHtml(detail.director)} ` : ''}${detail.cast ? `· Cast: ${escapeHtml(detail.cast)}` : ''}</div>` : ''}
                    <div class="netflix-hero-actions">
                        <button type="button" class="netflix-btn-play" onclick="playNetflixHeroPreview('${type}')">▶ Preview</button>
                        ${hasTrailer
                            ? `<button type="button" class="netflix-btn-trailer" onclick="setNetflixHeroMode('${type}', 'trailer')">🎬 Trailer</button>`
                            : `<a class="netflix-btn-trailer" href="${netflixSearchUrl}" target="_blank" rel="noopener noreferrer">🎬 Trailer Netflix</a>`}
                        <button type="button" class="netflix-btn-watchlist ${detail.in_watchlist ? 'is-added' : ''}" onclick="toggleNetflixWatchlist('${type}')">
                            ${detail.in_watchlist ? '✓ In Watchlist (TiviMate)' : '＋ Watchlist (TiviMate)'}
                        </button>
                    </div>
                </div>
            </div>
        `;
    }

    function extractYouTubeID(val) {
        if (!val) return '';
        const s = String(val).trim();
        if (/^[a-zA-Z0-9_-]{11}$/.test(s)) return s;
        const m = s.match(/(?:v=|\/embed\/|youtu\.be\/)([a-zA-Z0-9_-]{11})/);
        return m ? m[1] : '';
    }

    async function selectNetflixPosterItem(type, id) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !id) return;
        const base = (info.items || []).find(it => String(it.id) === String(id)) || { id, title: '' };
        info.selectedDetail = {
            id: String(id),
            type,
            title: base.title || '',
            poster: base.poster || '',
            backdrop: base.poster || '',
            plot: base.plot || '',
            genre: base.genre || '',
            year: base.year || '',
            rating: base.rating || '',
            loading: true,
            playerMode: 'info',
            selectedEpIdx: 0,
        };
        renderNetflixCatalogPanel(type);
        const heroEl = document.querySelector(`#${type}CatalogPanel .netflix-hero-banner`);
        if (heroEl) heroEl.scrollIntoView({ behavior: 'smooth', block: 'nearest' });

        try {
            const res = await fetch(`/admin/api/categories/item-detail?type=${encodeURIComponent(type)}&id=${encodeURIComponent(id)}`);
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            if (!info.selectedDetail || info.selectedDetail.id !== String(id)) return;
            info.selectedDetail = Object.assign({}, info.selectedDetail, data, {
                title: data.title || info.selectedDetail.title,
                poster: data.poster || info.selectedDetail.poster,
                backdrop: data.backdrop || data.poster || info.selectedDetail.poster,
                loading: false,
            });
            renderNetflixCatalogPanel(type);
        } catch (err) {
            if (info.selectedDetail && info.selectedDetail.id === String(id)) {
                info.selectedDetail.loading = false;
                renderNetflixCatalogPanel(type);
            }
        }
    }

    function onNetflixEpisodeChange(type, idxStr) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        info.selectedDetail.selectedEpIdx = Number(idxStr) || 0;
    }

    function playNetflixHeroPreview(type) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        const d = info.selectedDetail;
        if (type === 'vod') {
            const ext = d.container_extension || 'mp4';
            d.playUrl = `/admin/api/inspect/movie/${encodeURIComponent(d.id)}.${encodeURIComponent(ext)}`;
        } else {
            const eps = Array.isArray(d.episodes) ? d.episodes : [];
            const ep = eps[d.selectedEpIdx || 0];
            if (!ep || !ep.id) {
                if (typeof showToast === 'function') showToast('No episodes available for this series.', 'error');
                return;
            }
            const ext = ep.ext || 'mp4';
            d.playUrl = `/admin/api/inspect/series/${encodeURIComponent(ep.id)}.${encodeURIComponent(ext)}`;
        }
        d.playerMode = 'preview';
        renderNetflixCatalogPanel(type);
    }

    function setNetflixHeroMode(type, mode) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        info.selectedDetail.playerMode = mode;
        renderNetflixCatalogPanel(type);
    }

    function closeNetflixHero(type) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info) return;
        info.selectedDetail = null;
        renderNetflixCatalogPanel(type);
    }

    async function toggleNetflixWatchlist(type) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        const d = info.selectedDetail;
        try {
            const res = await fetch('/admin/api/watchlist/toggle', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    id: String(d.id),
                    type,
                    title: d.title || '',
                    poster: d.poster || '',
                    year: d.year || '',
                    genre: d.genre || '',
                    rating: d.rating || '',
                    plot: d.plot || '',
                }),
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
            d.in_watchlist = Boolean(data.added);
            renderNetflixCatalogPanel(type);
            if (typeof showToast === 'function') {
                showToast(data.message || (data.added ? 'Added to "★ WATCHLIST"' : 'Removed from "★ WATCHLIST"'), 'success');
            }
        } catch (err) {
            if (typeof showToast === 'function') showToast(err.message || 'Watchlist error', 'error');
        }
    }

    function closeNetflixCatalog(type) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        if (panel) {
            panel.style.display = 'none';
            panel.innerHTML = '';
        }
        if (state.browsingCatalog) delete state.browsingCatalog[type];
        const listEl = document.getElementById(`${type}List`);
        if (listEl) listEl.classList.remove('has-browsing');
        document.querySelectorAll(`#${type}List .category-item.is-browsing`).forEach(el => el.classList.remove('is-browsing'));
    }

    function filterByGroup(type, groupName) {
        if (!state.activeGroupFilter) state.activeGroupFilter = {};
        state.activeGroupFilter[type] = groupName;
        const isAll = (groupName === 'ALL');

        const searchInput = document.getElementById(`${type}SearchInput`);
        if (searchInput && searchInput.value) searchInput.value = '';

        const pills = document.querySelectorAll(`#${type}GroupPills .group-pill`);
        pills.forEach(p => {
            const pGroup = (p.dataset.group || '').toUpperCase();
            p.classList.toggle('active', pGroup === groupName.toUpperCase());
        });

        if (state.viewMode[type] !== 'flat') {
            const sections = document.querySelectorAll(`#${type}List .category-group-section`);
            sections.forEach(sec => {
                const secGroup = (sec.dataset.groupName || '').toUpperCase();
                if (isAll || secGroup === groupName.toUpperCase()) {
                    sec.style.display = 'block';
                    if (!isAll) sec.classList.remove('collapsed');
                    sec.querySelectorAll('.category-item').forEach(c => c.style.display = 'flex');
                } else {
                    sec.style.display = 'none';
                }
            });
        } else {
            const cards = document.querySelectorAll(`#${type}List .category-item`);
            cards.forEach(card => {
                const cardGroup = (card.dataset.group || '').toUpperCase();
                card.style.display = (isAll || cardGroup === groupName.toUpperCase()) ? 'flex' : 'none';
            });
        }

        const list = document.getElementById(`${type}List`);
        if (list) list.scrollTop = 0;
    }

    function selectGroup(type, cleanGroupId, check) {
        const checkboxes = document.querySelectorAll(`#groupSec_${type}_${cleanGroupId} .${type}-cb, .cb-group-${cleanGroupId}`);
        checkboxes.forEach(cb => {
            cb.checked = check;
            const card = cb.closest('.category-item');
            if (card) card.classList.toggle('is-checked', check);
        });

        updateGroupRatioBadge(type, cleanGroupId);
        updateCategoryCountBadge(type);
        markCategoryDirty(true);
        if (type === 'live') queueEPGProviderTVGuideRender();

        const groupHeader = document.querySelector(`#groupSec_${type}_${cleanGroupId} .group-header-name`);
        const gName = groupHeader ? groupHeader.innerText : cleanGroupId;
        showToast(`${check ? 'Selected all' : 'Cleared all'} ${checkboxes.length} categories in ${gName}`, check ? 'success' : 'info');
    }

    function toggleGroupCollapse(type, cleanGroupId) {
        const sec = document.getElementById(`groupSec_${type}_${cleanGroupId}`);
        if (!sec) return;
        const isCollapsed = sec.classList.toggle('collapsed');
        if (!state.collapsedGroups) state.collapsedGroups = {};
        if (!state.collapsedGroups[type]) state.collapsedGroups[type] = {};
        state.collapsedGroups[type][cleanGroupId] = isCollapsed;
    }

    function toggleSubgroupCollapse(subgroupKey) {
        const section = document.getElementById(`subgroupSec_${subgroupKey}`);
        if (!section) return;
        const isCollapsed = !section.classList.contains('collapsed');
        setSubgroupCollapsed(section, isCollapsed);
    }

    function setSubgroupCollapsed(section, isCollapsed) {
        if (!section) return;
        section.classList.toggle('collapsed', isCollapsed);
        if (!state.collapsedSubgroups) state.collapsedSubgroups = {};
        const subgroupKey = (section.id || '').replace('subgroupSec_', '');
        if (subgroupKey) state.collapsedSubgroups[subgroupKey] = isCollapsed;
        const button = section.querySelector('.category-subgroup-details');
        if (button) button.setAttribute('aria-expanded', String(!isCollapsed));
    }

    function selectSubgroup(type, cleanGroupId, subgroupKey, check) {
        const checkboxes = document.querySelectorAll(`#subgroupSec_${subgroupKey} .${type}-cb`);
        checkboxes.forEach(cb => {
            cb.checked = check;
            const card = cb.closest('.category-item');
            if (card) card.classList.toggle('is-checked', check);
        });

        const section = document.getElementById(`subgroupSec_${subgroupKey}`);
        if (section) {
            updateSubgroupSelectionControl(section);
            setSubgroupCollapsed(section, check || checkboxes.length === 0);
        }
        updateGroupRatioBadge(type, cleanGroupId);
        updateCategoryCountBadge(type);
        markCategoryDirty(true);
        if (type === 'live') queueEPGProviderTVGuideRender();
        showToast(`${check ? 'Selected all' : 'Cleared all'} ${checkboxes.length} FR categories`, check ? 'success' : 'info');
    }

    function updateSubgroupSelectionControl(section) {
        const selectAll = section.querySelector('.category-subgroup-select');
        const checkboxes = section.querySelectorAll('.category-item input[type="checkbox"]');
        if (!selectAll || !checkboxes.length) return;
        const checkedCount = Array.from(checkboxes).filter(cb => cb.checked).length;
        selectAll.checked = checkedCount === checkboxes.length;
        selectAll.indeterminate = false;
        const countBadge = section.querySelector('.group-header-badge[id^="subgroupCount_"]');
        if (countBadge) countBadge.textContent = `${checkedCount} / ${checkboxes.length}`;
    }

    function expandAllGroups(type, expand) {
        const sections = document.querySelectorAll(`#${type}List .category-group-section`);
        sections.forEach(sec => {
            sec.classList.toggle('collapsed', !expand);
            const id = (sec.id || '').replace(`groupSec_${type}_`, '');
            if (id && state.collapsedGroups && state.collapsedGroups[type]) {
                state.collapsedGroups[type][id] = !expand;
            }
        });
    }

    function toggleGroupedView(type) {
        if (!state.viewMode) state.viewMode = {};
        const current = state.viewMode[type] || 'grouped';
        const next = current === 'grouped' ? 'flat' : 'grouped';
        state.viewMode[type] = next;

        const btn = document.getElementById(`${type}ToggleViewBtn`);
        if (btn) {
            btn.innerHTML = next === 'grouped'
                ? `${icon('folder', 13)} <span>Grouped View</span>`
                : `${icon('layout-grid', 13)} <span>Flat View</span>`;
        }

        renderList(type);
    }

    function escapeHtml(str) {
        if (!str) return '';
        return String(str)
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#039;');
    }

    const _filterTimers = {};
    function filterList(type, query) {
        clearTimeout(_filterTimers[type]);
        _filterTimers[type] = setTimeout(() => _applyFilterList(type, query), 150);
    }

    async function searchAllCatalogItems(type, rawQuery) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        if (!panel) return;
        const q = (rawQuery || '').trim();
        if (!q) return;

        if (!state.browsingCatalog) state.browsingCatalog = {};
        state.browsingCatalog[type] = {
            categoryId: '',
            categoryName: `Results for "${q}"`,
            items: [],
            isGlobalSearch: true,
            query: q,
        };

        panel.style.display = 'block';
        panel.innerHTML = `
            <div class="netflix-catalog-header">
                <div class="netflix-catalog-title-wrap">
                    <span class="netflix-catalog-title">Results for "${escapeHtml(q)}"</span>
                </div>
                <div class="netflix-catalog-actions">
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
            </div>
            <div class="loading-state" style="padding: 32px 0;"><span class="spinner"></span> Searching across all categories...</div>
        `;

        try {
            const res = await fetch(`/admin/api/categories/items?type=${encodeURIComponent(type)}&q=${encodeURIComponent(q)}`);
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            if (!state.browsingCatalog[type] || !state.browsingCatalog[type].isGlobalSearch || state.browsingCatalog[type].query !== q) {
                return;
            }
            state.browsingCatalog[type].items = Array.isArray(data.items) ? data.items : [];
            renderNetflixCatalogPanel(type);
        } catch (err) {
            panel.innerHTML = `
                <div class="netflix-catalog-header">
                    <div class="netflix-catalog-title-wrap">
                        <span class="netflix-catalog-title">Results for "${escapeHtml(q)}"</span>
                    </div>
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
                <div class="help-text" style="padding: 18px 0;">Search error: ${escapeHtml(err.message || 'error')}</div>
            `;
        }
    }

    function _applyFilterList(type, query) {
        const rawQuery = (query || '').trim();
        query = rawQuery.toLowerCase();
        if (type === 'vod' || type === 'series') {
            const current = state.browsingCatalog && state.browsingCatalog[type];
            if (current && !current.isGlobalSearch) {
                renderNetflixCatalogPanel(type);
            } else if (query.length >= 2) {
                searchAllCatalogItems(type, rawQuery);
            } else if (current && current.isGlobalSearch && query.length === 0) {
                closeNetflixCatalog(type);
            }
        }
        const isGrouped = state.viewMode[type] !== 'flat';

        if (isGrouped) {
            const sections = document.querySelectorAll(`#${type}List .category-group-section`);
            sections.forEach(sec => {
                const groupName = (sec.dataset.groupName || '').toLowerCase();
                const cleanQuery = query.replace(/[|:]+$/, '').trim();
                const groupMatches = query.length > 0 && (groupName === query || groupName === cleanQuery || groupName.includes(query));
                const cards = sec.querySelectorAll('.category-item');
                let visibleCount = 0;

                cards.forEach(card => {
                    const cardName = (card.dataset.name || '').toLowerCase();
                    if (!query || groupMatches || cardName.includes(query)) {
                        card.style.display = 'flex';
                        visibleCount++;
                    } else {
                        card.style.display = 'none';
                    }
                });

                if (!query) {
                    const activePill = (state.activeGroupFilter && state.activeGroupFilter[type]) || 'ALL';
                    sec.style.display = (activePill === 'ALL' || activePill.toLowerCase() === groupName) ? 'block' : 'none';
                } else if (visibleCount > 0) {
                    sec.style.display = 'block';
                    sec.classList.remove('collapsed');
                } else {
                    sec.style.display = 'none';
                }
            });
        } else {
            const items = document.querySelectorAll(`#${type}List .category-item`);
            const activePill = (state.activeGroupFilter && state.activeGroupFilter[type]) || 'ALL';
            items.forEach(item => {
                const name = (item.dataset.name || '').toLowerCase();
                const group = (item.dataset.group || '').toLowerCase();
                if (!query) {
                    item.style.display = (activePill === 'ALL' || !activePill || activePill.toLowerCase() === group) ? 'flex' : 'none';
                } else if (name.includes(query) || group.includes(query)) {
                    item.style.display = 'flex';
                } else {
                    item.style.display = 'none';
                }
            });
        }
    }

    function selectAll(type, check) {
        const checkboxes = document.querySelectorAll(`.${type}-cb`);
        checkboxes.forEach(cb => {
            const card = cb.closest('.category-item');
            const sec = cb.closest('.category-group-section');
            const isCardVisible = card && card.style.display !== 'none';
            const isSecVisible = !sec || sec.style.display !== 'none';

            if (isCardVisible && isSecVisible) {
                cb.checked = check;
                if (card) card.classList.toggle('is-checked', check);
            }
        });

        const ratioBadges = document.querySelectorAll(`[id^="groupRatio_${type}_"]`);
        ratioBadges.forEach(badge => {
            const cleanId = badge.id.replace(`groupRatio_${type}_`, '');
            updateGroupRatioBadge(type, cleanId);
        });

        updateCategoryCountBadge(type);
        markCategoryDirty(true);
        if (type === 'live') queueEPGProviderTVGuideRender();
    }

    function itemNameForAttr(val) {
        return String(val == null ? '' : val);
    }

    async function browseCategoryCatalog(type, categoryId, categoryName, index) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        if (!panel || !categoryId) return;

        if (!state.browsingCatalog) state.browsingCatalog = {};
        state.browsingCatalog[type] = { categoryId: String(categoryId), categoryName, items: [], search: '' };

        const listEl = document.getElementById(`${type}List`);
        if (listEl) listEl.classList.add('has-browsing');
        document.querySelectorAll(`#${type}List .category-item.is-browsing`).forEach(el => el.classList.remove('is-browsing'));
        const activeCard = document.getElementById(`catItem_${type}_${index}`);
        if (activeCard) activeCard.classList.add('is-browsing');

        panel.style.display = 'block';
        panel.innerHTML = `
            <div class="netflix-catalog-header">
                <div class="netflix-catalog-title-wrap">
                    <span class="netflix-catalog-title">${escapeHtml(categoryName)}</span>
                </div>
                <div class="netflix-catalog-actions">
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
            </div>
            <div class="loading-state" style="padding: 32px 0;"><span class="spinner"></span> Loading posters...</div>
        `;
        panel.scrollIntoView({ behavior: 'smooth', block: 'nearest' });

        try {
            const res = await fetch(`/admin/api/categories/items?type=${encodeURIComponent(type)}&category_id=${encodeURIComponent(categoryId)}`);
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            if (!state.browsingCatalog[type] || state.browsingCatalog[type].categoryId !== String(categoryId)) return;
            state.browsingCatalog[type].items = Array.isArray(data.items) ? data.items : [];
            renderNetflixCatalogPanel(type);
        } catch (err) {
            panel.innerHTML = `
                <div class="netflix-catalog-header">
                    <div class="netflix-catalog-title-wrap">
                        <span class="netflix-catalog-title">${escapeHtml(categoryName)}</span>
                    </div>
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
                <div class="help-text" style="padding: 18px 0;">Unable to load list: ${escapeHtml(err.message || 'error')}</div>
            `;
        }
    }

    function extractItemGenres(genreStr) {
        if (!genreStr) return [];
        return String(genreStr)
            .split(/[,;|/]+/)
            .map(g => g.trim())
            .filter(Boolean);
    }

    function buildNetflixGenreSelectHtml(items, selectedGenre) {
        const counts = new Map();
        (items || []).forEach(it => {
            extractItemGenres(it.genre).forEach(g => {
                counts.set(g, (counts.get(g) || 0) + 1);
            });
        });
        const sortedGenres = Array.from(counts.entries()).sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
        const total = (items || []).length;
        let options = `<option value="ALL" ${!selectedGenre || selectedGenre === 'ALL' ? 'selected' : ''}>All Genres (${total})</option>`;
        sortedGenres.forEach(([genre, count]) => {
            const sel = selectedGenre === genre ? 'selected' : '';
            options += `<option value="${escapeHtml(genre)}" ${sel}>${escapeHtml(genre)} (${count})</option>`;
        });
        return `<select class="netflix-catalog-select" aria-label="Filter by genre" onchange="onNetflixGenreSelect(this)">${options}</select>`;
    }

    function onNetflixGenreSelect(selectEl) {
        if (!selectEl) return;
        const panel = selectEl.closest('.netflix-catalog-panel');
        if (!panel) return;
        const type = panel.id === 'vodCatalogPanel' ? 'vod' : 'series';
        if (!state.browsingCatalog || !state.browsingCatalog[type]) return;
        state.browsingCatalog[type].selectedGenre = selectEl.value || 'ALL';
        renderNetflixCatalogPanel(type);
    }

    function getNetflixGridCols() {
        const w = window.innerWidth || 1400;
        if (w <= 520) return 2;
        if (w <= 800) return 3;
        if (w <= 1200) return 4;
        return 6;
    }

    function buildNetflixPosterCardsHtml(filtered, heroHtml, selectedId) {
        if (!filtered.length) {
            return `<div class="help-text" style="grid-column: 1 / -1; padding: 20px 0;">No titles found for this genre in this category.</div>`;
        }
        const cols = getNetflixGridCols();
        const selIdx = (heroHtml && selectedId)
            ? filtered.findIndex(it => String(it.id) === String(selectedId))
            : -1;
        const insertBeforeIdx = selIdx >= 0 ? Math.floor(selIdx / cols) * cols : -1;

        return filtered.map((it, idx) => {
            const prefixHero = (idx === insertBeforeIdx && heroHtml) ? heroHtml : '';
            const isSelected = selectedId && String(it.id) === String(selectedId);
            const posterUrl = it.poster ? `/admin/api/media-proxy?url=${encodeURIComponent(it.poster)}` : '';
            const genres = extractItemGenres(it.genre);
            const genreBadge = genres.length ? genres.slice(0, 2).join(' · ') : '';
            const metaLine = genreBadge || it.category || '';
            return `${prefixHero}
                <div class="netflix-poster-card ${isSelected ? 'is-selected-poster' : ''}" onclick="selectNetflixPosterItem('${escapeHtml(it._type || '')}', '${escapeHtml(String(it.id))}')" title="${escapeHtml(it.title || '')}">
                    <div class="netflix-poster-thumb">
                        ${posterUrl
                            ? `<img src="${posterUrl}" alt="${escapeHtml(it.title || '')}" loading="lazy" onerror="this.style.display='none';this.nextElementSibling.style.display='flex';"><div class="netflix-poster-fallback" style="display:none;">${escapeHtml(it.title || 'No image')}</div>`
                            : `<div class="netflix-poster-fallback">${escapeHtml(it.title || 'No image')}</div>`}
                        ${it.rating ? `<span class="netflix-poster-rating">★ ${escapeHtml(it.rating)}</span>` : ''}
                        ${it.year ? `<span class="netflix-poster-year">${escapeHtml(it.year)}</span>` : ''}
                    </div>
                    <div class="netflix-poster-meta">
                        <div class="netflix-poster-title">${escapeHtml(it.title || '')}</div>
                        ${metaLine ? `<div class="netflix-poster-genre">${escapeHtml(metaLine)}</div>` : '<div class="netflix-poster-genre netflix-poster-genre-empty">Genre not specified</div>'}
                    </div>
                </div>
            `;
        }).join('');
    }

    function buildNetflixGroupedCatalogHtml(filtered, type, heroHtml, selectedId) {
        if (!filtered.length) {
            return `<div class="netflix-poster-grid"><div class="help-text" style="grid-column: 1 / -1; padding: 20px 0;">No titles found for this genre in this category.</div></div>`;
        }
        const groups = new Map();
        filtered.forEach(it => {
            const parsed = extractCategoryGroup(it.category || '');
            let groupName = parsed.group || 'Other';
            if (type === 'vod') groupName = normalizeMovieLanguageGroup(groupName, parsed.cleanTitle);
            if (type === 'series') groupName = normalizeSeriesLanguageGroup(groupName, parsed.cleanTitle);
            if (!groups.has(groupName)) groups.set(groupName, []);
            groups.get(groupName).push(it);
        });
        let html = '';
        groups.forEach((catItems, groupName) => {
            catItems.sort((a, b) => (a.title || '').localeCompare(b.title || ''));
            const hasSelected = Boolean(selectedId && catItems.some(it => String(it.id) === String(selectedId)));
            html += `
                <div class="netflix-category-section">
                    <div class="netflix-category-section-header">
                        <span class="netflix-category-section-name">${escapeHtml(groupName)}</span>
                        <span class="netflix-category-section-count">${catItems.length}</span>
                    </div>
                    <div class="netflix-poster-grid">
                        ${buildNetflixPosterCardsHtml(catItems, hasSelected ? heroHtml : '', selectedId)}
                    </div>
                </div>
            `;
        });
        return html;
    }

    function renderNetflixCatalogPanel(type) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!panel || !info) return;

        const items = (info.items || []).map(it => Object.assign({}, it, { _type: type }));
        const selectedGenre = info.selectedGenre || 'ALL';
        const searchEl = document.getElementById(`${type}SearchInput`);
        const searchQuery = searchEl ? searchEl.value.trim().toLowerCase() : '';
        const filtered = items.filter(it => {
            if (selectedGenre !== 'ALL' && !extractItemGenres(it.genre).includes(selectedGenre)) {
                return false;
            }
            if (!info.isGlobalSearch && searchQuery && !(it.title || '').toLowerCase().includes(searchQuery)) {
                return false;
            }
            return true;
        });

        const selectedId = info.selectedDetail ? info.selectedDetail.id : '';
        const heroHtml = buildNetflixHeroHtml(type, info.selectedDetail);
        const bodyHtml = info.isGlobalSearch
            ? buildNetflixGroupedCatalogHtml(filtered, type, heroHtml, selectedId)
            : `<div class="netflix-poster-grid">${buildNetflixPosterCardsHtml(filtered, heroHtml, selectedId)}</div>`;

        panel.innerHTML = `
            <div class="netflix-catalog-header">
                <div class="netflix-catalog-title-wrap">
                    <span class="netflix-catalog-title">${escapeHtml(info.categoryName)}</span>
                    <span class="netflix-catalog-count">${filtered.length} ${type === 'vod' ? 'movies' : 'series'}</span>
                </div>
                <div class="netflix-catalog-actions">
                    ${buildNetflixGenreSelectHtml(items, selectedGenre)}
                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixCatalog('${type}')">Close</button>
                </div>
            </div>
            ${bodyHtml}
        `;
    }

    function buildNetflixHeroHtml(type, detail) {
        if (!detail) return '';
        const bgUrl = detail.backdrop || detail.poster
            ? `/admin/api/media-proxy?url=${encodeURIComponent(detail.backdrop || detail.poster)}`
            : '';
        const bgStyle = bgUrl ? `background-image: url('${bgUrl}');` : '';

        if (detail.playerMode === 'preview' && detail.playUrl) {
            return `
                <div class="netflix-hero-banner">
                    <div class="netflix-hero-player-wrap">
                        <div class="netflix-hero-player-bar">
                            <span style="font-weight:700; color:#fff;">▶ Preview : ${escapeHtml(detail.title || '')}</span>
                            <div style="display:flex; gap:8px;">
                                <button type="button" class="btn btn-secondary btn-sm" onclick="setNetflixHeroMode('${type}', 'info')">← Back to banner</button>
                                <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixHero('${type}')">✕</button>
                            </div>
                        </div>
                        <video src="${escapeHtml(detail.playUrl)}" controls autoplay playsinline></video>
                    </div>
                </div>
            `;
        }

        if (detail.playerMode === 'trailer' && detail.youtube_trailer) {
            const ytId = extractYouTubeID(detail.youtube_trailer);
            if (ytId) {
                return `
                    <div class="netflix-hero-banner">
                        <div class="netflix-hero-player-wrap">
                            <div class="netflix-hero-player-bar">
                                <span style="font-weight:700; color:#fff;">🎬 Trailer : ${escapeHtml(detail.title || '')}</span>
                                <div style="display:flex; gap:8px;">
                                    <button type="button" class="btn btn-secondary btn-sm" onclick="setNetflixHeroMode('${type}', 'info')">← Back to banner</button>
                                    <button type="button" class="btn btn-secondary btn-sm" onclick="closeNetflixHero('${type}')">✕</button>
                                </div>
                            </div>
                            <iframe src="https://www.youtube.com/embed/${encodeURIComponent(ytId)}?autoplay=1&rel=0" allow="autoplay; encrypted-media; fullscreen" allowfullscreen></iframe>
                        </div>
                    </div>
                `;
            }
        }

        const episodes = Array.isArray(detail.episodes) ? detail.episodes : [];
        const seasonCounts = new Map();
        episodes.forEach(ep => {
            const s = String(ep.season || '1');
            seasonCounts.set(s, (seasonCounts.get(s) || 0) + 1);
        });
        const seasonCount = seasonCounts.size;

        const metaParts = [type === 'vod' ? 'Movie' : 'Series'];
        if (detail.genre) metaParts.push(detail.genre);
        if (detail.year) metaParts.push(detail.year);
        if (type === 'vod' && detail.duration) metaParts.push(detail.duration);

        let seasonsLineHtml = '';
        if (type === 'series' && seasonCount > 0) {
            seasonsLineHtml = `<div class="netflix-hero-seasons">${seasonCount} ${seasonCount > 1 ? 'seasons' : 'season'} · ${episodes.length} ${episodes.length > 1 ? 'episodes' : 'episode'}</div>`;
        }

        const hasTrailer = Boolean(extractYouTubeID(detail.youtube_trailer));
        const netflixSearchUrl = `https://www.netflix.com/search?q=${encodeURIComponent(detail.title || '')}`;

        return `
            <div class="netflix-hero-banner" style="${bgStyle}">
                <div class="netflix-hero-overlay"></div>
                <button type="button" class="netflix-hero-close" onclick="closeNetflixHero('${type}')" title="Close">✕</button>
                <div class="netflix-hero-content">
                    <div class="netflix-hero-kicker">${type === 'vod' ? 'MOVIE' : 'SERIES'} ${detail.loading ? '· Loading details...' : ''}</div>
                    <div class="netflix-hero-title">${escapeHtml(detail.title || '')}</div>
                    <div class="netflix-hero-meta">
                        <span>${escapeHtml(metaParts.join(' · '))}</span>
                        ${detail.rating ? `<span class="netflix-hero-rating">★ ${escapeHtml(detail.rating)}</span>` : ''}
                    </div>
                    ${seasonsLineHtml}
                    ${detail.plot ? `<div class="netflix-hero-plot">${escapeHtml(detail.plot)}</div>` : ''}
                    ${(detail.cast || detail.director) ? `<div class="netflix-hero-credits">${detail.director ? `Director: ${escapeHtml(detail.director)} ` : ''}${detail.cast ? `· Cast: ${escapeHtml(detail.cast)}` : ''}</div>` : ''}
                    <div class="netflix-hero-actions">
                        <button type="button" class="netflix-btn-play" onclick="playNetflixHeroPreview('${type}')">▶ Preview</button>
                        ${hasTrailer
                            ? `<button type="button" class="netflix-btn-trailer" onclick="setNetflixHeroMode('${type}', 'trailer')">🎬 Trailer</button>`
                            : `<a class="netflix-btn-trailer" href="${netflixSearchUrl}" target="_blank" rel="noopener noreferrer">🎬 Trailer Netflix</a>`}
                        <button type="button" class="netflix-btn-watchlist ${detail.in_watchlist ? 'is-added' : ''}" onclick="toggleNetflixWatchlist('${type}')">
                            ${detail.in_watchlist ? '✓ In Watchlist (TiviMate)' : '＋ Watchlist (TiviMate)'}
                        </button>
                    </div>
                </div>
            </div>
        `;
    }

    function extractYouTubeID(val) {
        if (!val) return '';
        const s = String(val).trim();
        if (/^[a-zA-Z0-9_-]{11}$/.test(s)) return s;
        const m = s.match(/(?:v=|\/embed\/|youtu\.be\/)([a-zA-Z0-9_-]{11})/);
        return m ? m[1] : '';
    }

    async function selectNetflixPosterItem(type, id) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !id) return;
        const base = (info.items || []).find(it => String(it.id) === String(id)) || { id, title: '' };
        info.selectedDetail = {
            id: String(id),
            type,
            title: base.title || '',
            poster: base.poster || '',
            backdrop: base.poster || '',
            plot: base.plot || '',
            genre: base.genre || '',
            year: base.year || '',
            rating: base.rating || '',
            loading: true,
            playerMode: 'info',
            selectedEpIdx: 0,
        };
        renderNetflixCatalogPanel(type);
        const heroEl = document.querySelector(`#${type}CatalogPanel .netflix-hero-banner`);
        if (heroEl) heroEl.scrollIntoView({ behavior: 'smooth', block: 'nearest' });

        try {
            const res = await fetch(`/admin/api/categories/item-detail?type=${encodeURIComponent(type)}&id=${encodeURIComponent(id)}`);
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            if (!info.selectedDetail || info.selectedDetail.id !== String(id)) return;
            info.selectedDetail = Object.assign({}, info.selectedDetail, data, {
                title: data.title || info.selectedDetail.title,
                poster: data.poster || info.selectedDetail.poster,
                backdrop: data.backdrop || data.poster || info.selectedDetail.poster,
                loading: false,
            });
            renderNetflixCatalogPanel(type);
        } catch (err) {
            if (info.selectedDetail && info.selectedDetail.id === String(id)) {
                info.selectedDetail.loading = false;
                renderNetflixCatalogPanel(type);
            }
        }
    }

    function onNetflixEpisodeChange(type, idxStr) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        info.selectedDetail.selectedEpIdx = Number(idxStr) || 0;
    }

    function playNetflixHeroPreview(type) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        const d = info.selectedDetail;
        if (type === 'vod') {
            const ext = d.container_extension || 'mp4';
            d.playUrl = `/admin/api/inspect/movie/${encodeURIComponent(d.id)}.${encodeURIComponent(ext)}`;
        } else {
            const eps = Array.isArray(d.episodes) ? d.episodes : [];
            const ep = eps[d.selectedEpIdx || 0];
            if (!ep || !ep.id) {
                if (typeof showToast === 'function') showToast('No episodes available for this series.', 'error');
                return;
            }
            const ext = ep.ext || 'mp4';
            d.playUrl = `/admin/api/inspect/series/${encodeURIComponent(ep.id)}.${encodeURIComponent(ext)}`;
        }
        d.playerMode = 'preview';
        renderNetflixCatalogPanel(type);
    }

    function setNetflixHeroMode(type, mode) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        info.selectedDetail.playerMode = mode;
        renderNetflixCatalogPanel(type);
    }

    function closeNetflixHero(type) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info) return;
        info.selectedDetail = null;
        renderNetflixCatalogPanel(type);
    }

    async function toggleNetflixWatchlist(type) {
        const info = state.browsingCatalog && state.browsingCatalog[type];
        if (!info || !info.selectedDetail) return;
        const d = info.selectedDetail;
        try {
            const res = await fetch('/admin/api/watchlist/toggle', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    id: String(d.id),
                    type,
                    title: d.title || '',
                    poster: d.poster || '',
                    year: d.year || '',
                    genre: d.genre || '',
                    rating: d.rating || '',
                    plot: d.plot || '',
                }),
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
            d.in_watchlist = Boolean(data.added);
            renderNetflixCatalogPanel(type);
            if (typeof showToast === 'function') {
                showToast(data.message || (data.added ? 'Added to "★ WATCHLIST"' : 'Removed from "★ WATCHLIST"'), 'success');
            }
        } catch (err) {
            if (typeof showToast === 'function') showToast(err.message || 'Watchlist error', 'error');
        }
    }

    function closeNetflixCatalog(type) {
        const panel = document.getElementById(`${type}CatalogPanel`);
        if (panel) {
            panel.style.display = 'none';
            panel.innerHTML = '';
        }
        if (state.browsingCatalog) delete state.browsingCatalog[type];
        const listEl = document.getElementById(`${type}List`);
        if (listEl) listEl.classList.remove('has-browsing');
        document.querySelectorAll(`#${type}List .category-item.is-browsing`).forEach(el => el.classList.remove('is-browsing'));
    }

    async function saveFilters() {
        const btns = document.querySelectorAll('.tab-content .btn, #stickySaveBar .btn');
        btns.forEach(b => { if (b.innerText.includes('Save')) b.disabled = true; });

        const getSelected = (type) => {
            if (!state.renderedTabs[type]) {
                const items = state[type] || [];
                const selected = items.filter(item => isSelected(type, item.category_name)).map(item => item.category_name);
                if (selected.length === items.length) return [];
                return selected;
            }
            const checkboxes = document.querySelectorAll(`.${type}-cb`);
            const total = checkboxes.length;
            const checked = Array.from(checkboxes).filter(cb => cb.checked).map(cb => cb.value);
            if (checked.length === total) return [];
            return checked;
        };

        const payload = {
            allowed_live_categories: getSelected('live'),
            allowed_vod_categories: getSelected('vod'),
            allowed_series_categories: getSelected('series')
        };

        try {
            const res = await fetch('/admin/api/filters', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            if (!res.ok) throw new Error('HTTP ' + res.status);

            state.filters = payload;
            markCategoryDirty(false);
            showToast('Filter presets saved successfully!', 'success');
            updateCategoryCountBadge('live');
            updateCategoryCountBadge('vod');
            updateCategoryCountBadge('series');
            renderEPGProviderTVGuide();
            saveEPGGuideSelection();
        } catch (e) {
            showToast('Error saving filters: ' + e.message, 'error');
        } finally {
            btns.forEach(b => { if (b.innerText.includes('Save')) b.disabled = false; });
        }
    }

    let headerConnectionStatus = 'loading';
    let headerConnectionText = 'Checking...';
    let headerUpdateAvailable = false;
    let headerUpdateTitle = 'Check for updates from GitHub';

    function renderHeaderStatusBadge() {
        const badge = document.getElementById('statusBadge');
        const textElem = document.getElementById('statusText');
        if (!badge || !textElem) return;

        badge.title = headerUpdateTitle;

        if (headerConnectionStatus !== 'online') {
            badge.className = 'status-badge ' + headerConnectionStatus;
            textElem.innerText = headerConnectionText;
            return;
        }

        if (headerUpdateAvailable) {
            badge.className = 'status-badge error';
            textElem.innerText = 'Update available';
        } else {
            badge.className = 'status-badge online';
            textElem.innerText = headerConnectionText || 'Connected';
        }
    }

    function updateStatusBadge(status, text) {
        headerConnectionStatus = status;
        headerConnectionText = text;
        renderHeaderStatusBadge();
    }

    let toastTimer = null;
    function showToast(msg, type = 'success') {
        const toast = document.getElementById('toast');
        const iconEl = document.getElementById('toastIcon');
        const textEl = document.getElementById('toastMsg');

        const iconMap = {
            success: `<span style="color:var(--success); display:inline-flex;">${icon('check-circle-2', 18)}</span>`,
            warning: `<span style="color:var(--warning); display:inline-flex;">${icon('alert-triangle', 18)}</span>`,
            error: `<span style="color:var(--danger); display:inline-flex;">${icon('x-circle', 18)}</span>`,
            info: `<span style="color:var(--color-primary); display:inline-flex;">${icon('info', 18)}</span>`
        };

        if (iconEl) iconEl.innerHTML = iconMap[type] || iconMap.info;
        if (textEl) textEl.innerText = msg;
        toast.className = 'toast show ' + type;

        if (toastTimer) clearTimeout(toastTimer);
        toastTimer = setTimeout(() => {
            toast.className = 'toast ' + type;
        }, 3500);
    }

    // =========================================================
    // 6. ADMIN AUTH & USER ACCOUNTS
    // =========================================================
    async function loadAdminAuth() {
        try {
            const res = await fetch('/admin/api/admin-auth');
            if (res.ok) {
                const data = await res.json();
                const userInput = document.getElementById('adminAuthUser');
                if (userInput && data.username) {
                    userInput.value = data.username;
                }
            }
        } catch (e) {
            console.error('Failed loading admin auth:', e);
        }
    }

    async function saveAdminCredentials(e) {
        e.preventDefault();
        const userInput = document.getElementById('adminAuthUser');
        const passInput = document.getElementById('adminAuthPass');
        const btn = document.getElementById('saveAdminAuthBtn');

        const username = userInput.value.trim();
        const password = passInput.value.trim();

        if (!username || !password) {
            showToast('Username and password cannot be empty', 'error');
            return;
        }

        btn.disabled = true;
        btn.innerHTML = '<span class="spinner"></span> Saving...';

        try {
            const res = await fetch('/admin/api/admin-auth', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            });
            const data = await res.json();

            if (res.ok && data.success) {
                showToast('Admin credentials updated! Use them next time you log in.', 'success');
                passInput.value = '';
                passInput.placeholder = '•••••••• (Saved)';
            } else {
                showToast(data.error || 'Failed updating admin credentials', 'error');
            }
        } catch (err) {
            showToast('Error saving admin credentials: ' + err.message, 'error');
        } finally {
            btn.disabled = false;
            btn.innerHTML = `${icon('save', 15)} <span>Save Admin Credentials</span>`;
        }
    }

    async function loadUsers() {
        await loadAdminAuth();
        try {
            const res = await fetch('/admin/api/users');
            if (!res.ok) throw new Error('HTTP ' + res.status);
            const data = await res.json();
            state.users = data.users || [];
            state.defaultUser = data.default_user || '';
            document.getElementById('usersBadge').innerText = state.users.length;
            renderUsers();
        } catch (e) {
            console.error('Error loading users:', e);
            document.getElementById('usersListContainer').innerHTML = `
                <div class="status-callout error">
                    Failed to load users: ${escapeHtml(e.message)}
                </div>
            `;
        }
    }

    function escapeJs(str) {
        if (!str) return '';
        return String(str).replace(/\\/g, '\\\\').replace(/'/g, "\\'").replace(/"/g, '\\"');
    }

    function copyUserSetup(username, password) {
        const origin = window.location.origin;
        const text = `IPTV Proxy Credentials & Setup:
Server: ${origin}
Username: ${username}
Password: ${password}

M3U Playlist URL:
${origin}/get.php?username=${encodeURIComponent(username)}&password=${encodeURIComponent(password)}&type=m3u_plus&output=ts

XMLTV EPG URL:
${origin}/xmltv.php?username=${encodeURIComponent(username)}&password=${encodeURIComponent(password)}`;

        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(text).then(() => {
                showToast(`Copied IPTV setup for '${username}' to clipboard!`, 'success');
            }).catch(() => {
                prompt(`Copy IPTV setup for '${username}':`, text);
            });
        } else {
            prompt(`Copy IPTV setup for '${username}':`, text);
        }
    }

    function formatLastLogin(value) {
        if (!value) return 'Never';
        const d = new Date(value);
        if (isNaN(d.getTime()) || d.getFullYear() < 2000) return 'Never';
        const pad = (n) => String(n).padStart(2, '0');
        return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
    }

    function renderUsers() {
        const container = document.getElementById('usersListContainer');
        if (!state.users || state.users.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <div class="empty-state-icon">${icon('users', 24)}</div>
                    <div class="empty-state-title">No Player Users Configured</div>
                    <p class="subtitle" style="margin-bottom:1.25rem;">Add credentials to allow IPTV apps and devices to authenticate through this proxy.</p>
                    <button type="button" class="btn" onclick="openUserModal(-1)">
                        ${icon('plus', 15)}
                        <span>Add Your First User</span>
                    </button>
                </div>
            `;
            return;
        }

        let tableHtml = `
            <div class="table-responsive">
                <table class="url-list-table users-table">
                    <thead>
                        <tr>
                            <th>User</th>
                            <th>Password</th>
                            <th>Limit</th>
                            <th>Connections</th>
                            <th>Last Log</th>
                            <th>Status</th>
                            <th style="text-align:right;">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
        `;

        state.users.forEach((u, idx) => {
            const isDefault = (u.username === state.defaultUser);
            const isUnlimited = (u.max_connections <= 0);
            const limitText = isUnlimited
                ? '<span style="color:var(--info); font-weight:600;">Unlimited</span>'
                : `${u.max_connections} device${u.max_connections > 1 ? 's' : ''}`;
            const activeCount = u.active_connections || 0;
            const activeBadge = activeCount > 0
                ? `<span class="url-pill online"><span class="status-dot" style="background:var(--success);"></span> ${activeCount} active</span>`
                : `<span class="url-pill">Idle</span>`;

            const isEnabled = u.enabled !== false;
            const pwdInputId = `userPwd_${idx}`;

            tableHtml += `
                <tr id="userRow_${idx}">
                    <td>
                        ${isDefault
                            ? `<span class="user-name-label is-default" title="Default Admin"><span class="status-dot"></span><span>${escapeHtml(u.username)}</span></span>`
                            : `<span class="user-name-label">${escapeHtml(u.username)}</span>`}
                    </td>
                    <td>
                        <div style="display:inline-flex; align-items:center; gap:6px;">
                            <input type="password" id="${pwdInputId}" class="readonly-pwd-input" value="${escapeHtml(u.password)}" readonly>
                            <button type="button" class="btn btn-secondary btn-sm" onclick="togglePasswordVisibility('${pwdInputId}')" title="Show/Hide">${icon('eye', 14)}</button>
                        </div>
                    </td>
                    <td>${limitText}</td>
                    <td>${activeBadge}</td>
                    <td style="color:var(--text-secondary); font-size:0.85em; white-space:nowrap;">${formatLastLogin(u.last_login)}</td>
                    <td>
                        <label class="switch-toggle">
                            <input type="checkbox" ${isEnabled ? 'checked' : ''} onchange="toggleUserEnabled(${idx})">
                            <span style="color:${isEnabled ? 'var(--success)' : 'var(--text-secondary)'}; font-weight:600;">
                                ${isEnabled ? 'Active' : 'Disabled'}
                            </span>
                        </label>
                    </td>
                    <td style="text-align:right; white-space:nowrap;">
                        <div class="table-action-group">
                            <button type="button" class="btn btn-secondary btn-sm" onclick="toggleUserInlineEdit(${idx})" title="Edit user" aria-label="Edit">${icon('pencil', 14)}</button>
                            <button type="button" class="btn btn-danger btn-sm" onclick="deleteUser('${escapeJs(u.id)}', '${escapeJs(u.username)}')" title="Delete user" aria-label="Delete">${icon('trash-2', 14)}</button>
                        </div>
                    </td>
                </tr>
                <tr id="userInlineEditRow_${idx}" class="inline-edit-row" style="display:none;">
                    <td colspan="7">
                        <div class="inline-edit-card">
                            <div class="section-header" style="margin-bottom:var(--space-4);">
                                <div>${isDefault ? '<span class="url-pill active">Default Admin</span>' : ''}</div>
                                <button type="button" class="modal-close" onclick="toggleUserInlineEdit(${idx}, false)" title="Close">${icon('x', 15)}</button>
                            </div>
                            <form onsubmit="event.preventDefault(); saveUserInline(${idx});">
                                <div class="user-inline-edit-grid">
                                    <div class="form-group">
                                        <label for="inlineUser_${idx}">Username</label>
                                        <input type="text" id="inlineUser_${idx}" value="${escapeHtml(u.username)}" required>
                                    </div>
                                    <div class="form-group">
                                        <label for="inlinePass_${idx}">Password</label>
                                        <div class="input-wrapper">
                                            <input type="password" id="inlinePass_${idx}" class="input-with-toggle" value="${escapeHtml(u.password)}" required>
                                            <button type="button" class="toggle-pwd" onclick="togglePasswordVisibility('inlinePass_${idx}')">${icon('eye', 16)}</button>
                                        </div>
                                    </div>
                                    <div class="form-group">
                                        <label for="inlineMax_${idx}">Max Streams</label>
                                        <div style="min-height:42px; display:flex; align-items:center;">
                                            <label class="switch-toggle">
                                                <input type="checkbox" id="inlineMax_${idx}" ${isUnlimited ? 'checked' : ''} onchange="const lbl=this.nextElementSibling; lbl.textContent=this.checked?'Unlimited':'1'; lbl.style.color=this.checked?'var(--info)':'var(--text-primary)';">
                                                <span style="font-weight:600; color:${isUnlimited ? 'var(--info)' : 'var(--text-primary)'};">${isUnlimited ? 'Unlimited' : '1'}</span>
                                            </label>
                                        </div>
                                    </div>
                                    <div class="form-group">
                                        <label for="inlineEnabled_${idx}">Account Status</label>
                                        <div style="min-height:42px; display:flex; align-items:center;">
                                            <label class="switch-toggle">
                                                <input type="checkbox" id="inlineEnabled_${idx}" ${isEnabled ? 'checked' : ''} onchange="const lbl=this.nextElementSibling; lbl.textContent=this.checked?'Enabled':'Disabled'; lbl.style.color=this.checked?'var(--success)':'var(--text-secondary)';">
                                                <span style="font-weight:600; color:${isEnabled ? 'var(--success)' : 'var(--text-secondary)'};">${isEnabled ? 'Enabled' : 'Disabled'}</span>
                                            </label>
                                        </div>
                                    </div>
                                </div>
                                <div class="form-actions" style="margin-top:var(--space-4);">
                                    <button type="button" class="btn btn-secondary btn-sm" onclick="toggleUserInlineEdit(${idx}, false)">Cancel</button>
                                    <button type="submit" class="btn btn-sm">${icon('save', 14)} <span>Save Changes</span></button>
                                </div>
                            </form>
                        </div>
                    </td>
                </tr>
            `;
        });

        tableHtml += `
                    </tbody>
                </table>
            </div>
        `;

        container.innerHTML = tableHtml;
    }

    function toggleUserInlineEdit(idx, force) {
        const row = document.getElementById(`userInlineEditRow_${idx}`);
        if (!row) return;
        const shouldOpen = (force !== undefined) ? force : (row.style.display === 'none');

        if (shouldOpen) {
            document.querySelectorAll('[id^="userInlineEditRow_"]').forEach(r => {
                r.style.display = 'none';
            });
            row.style.display = 'table-row';
            const input = document.getElementById(`inlineUser_${idx}`);
            if (input) input.focus();
        } else {
            row.style.display = 'none';
        }
    }

    async function saveUserInline(idx) {
        if (!state.users || !state.users[idx]) return;
        const u = state.users[idx];
        const username = (document.getElementById(`inlineUser_${idx}`).value || '').trim();
        const password = document.getElementById(`inlinePass_${idx}`).value;
        const maxConns = document.getElementById(`inlineMax_${idx}`).checked ? 0 : 1;
        const enabled = document.getElementById(`inlineEnabled_${idx}`).checked;

        if (!username) {
            showToast('Username is required', 'warning');
            return;
        }
        if (!password) {
            showToast('Password is required', 'warning');
            return;
        }

        const payload = { id: u.id || '', username, password, max_connections: maxConns, enabled };

        try {
            const res = await fetch('/admin/api/users', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);

            showToast(data.message || `User ${username} saved successfully!`, 'success');
            await loadUsers();
        } catch (e) {
            showToast('Error saving user: ' + e.message, 'error');
        }
    }

    function toggleAddUserInline(show) {
        const box = document.getElementById('inlineAddUserBox');
        if (!box) return;
        const isVisible = (show !== undefined) ? show : (box.style.display === 'none');
        box.style.display = isVisible ? 'block' : 'none';
        if (isVisible) {
            document.getElementById('newInlineUsername').value = '';
            document.getElementById('newInlinePassword').value = '';
            document.getElementById('newInlineMaxConns').value = '0';
            document.getElementById('newInlineEnabled').checked = true;
            document.getElementById('newInlineUsername').focus();
            box.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
        }
    }

    async function saveNewUserInline() {
        const username = (document.getElementById('newInlineUsername').value || '').trim();
        const password = document.getElementById('newInlinePassword').value;
        const maxConns = parseInt(document.getElementById('newInlineMaxConns').value, 10) || 0;
        const enabled = document.getElementById('newInlineEnabled').checked;

        if (!username) {
            showToast('Username is required', 'warning');
            return;
        }
        if (!password) {
            showToast('Password is required', 'warning');
            return;
        }

        const payload = { id: '', username, password, max_connections: maxConns, enabled };

        try {
            const res = await fetch('/admin/api/users', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);

            showToast(data.message || `User ${username} created successfully!`, 'success');
            toggleAddUserInline(false);
            await loadUsers();
        } catch (e) {
            showToast('Error creating user: ' + e.message, 'error');
        }
    }

    function openUserModal(index) {
        if (index >= 0 && state.users && state.users[index]) {
            toggleUserInlineEdit(index, true);
        } else {
            toggleAddUserInline(true);
        }
    }

    function closeUserModal() {
        const modal = document.getElementById('userModal');
        if (modal) modal.classList.remove('open');
        toggleAddUserInline(false);
    }

    async function saveUserFromModal() {
        const id = document.getElementById('modalUserId').value.trim();
        const username = document.getElementById('modalUsername').value.trim();
        const password = document.getElementById('modalUserPassword').value;
        const maxConns = parseInt(document.getElementById('modalUserMaxConns').value, 10) || 0;
        const enabled = document.getElementById('modalUserEnabled').checked;

        if (!username) { showToast('Username is required', 'warning'); return; }
        if (!password) { showToast('Password is required', 'warning'); return; }

        try {
            const res = await fetch('/admin/api/users', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ id, username, password, max_connections: maxConns, enabled })
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);

            showToast(data.message || 'User saved successfully!', 'success');
            closeUserModal();
            await loadUsers();
        } catch (e) {
            showToast('Error saving user: ' + e.message, 'error');
        }
    }

    async function toggleUserEnabled(index) {
        if (!state.users[index]) return;
        const u = state.users[index];
        u.enabled = !u.enabled;

        try {
            const res = await fetch('/admin/api/users', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(u)
            });
            if (!res.ok) throw new Error('HTTP ' + res.status);
            showToast(`User ${u.username} ${u.enabled ? 'enabled' : 'disabled'}`, 'success');
            await loadUsers();
        } catch (e) {
            showToast('Error updating user: ' + e.message, 'error');
            await loadUsers();
        }
    }

    async function deleteUser(id, username) {
        if (!confirm(`Are you sure you want to delete user account "${username}"?`)) return;

        try {
            const res = await fetch(`/admin/api/users/${encodeURIComponent(id)}`, { method: 'DELETE' });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);

            showToast(`User "${username}" deleted`, 'success');
            await loadUsers();
        } catch (e) {
            showToast('Error deleting user: ' + e.message, 'error');
        }
    }

    // =========================================================
    // 7. LIVE STREAM HUB MONITORING
    // =========================================================
    let streamRefreshTimer = null;

    function updateStreamRelayUI(enabled) {
        const toggle = document.getElementById('streamRelayToggle');
        const pill = document.getElementById('relayStatusPill');
        const label = document.getElementById('relayToggleLabel');
        const engine = document.getElementById('statStreamingEngine');
        const btnMux = document.getElementById('segRelayMux');
        const btnDirect = document.getElementById('segRelayDirect');

        if (btnMux && btnDirect) {
            btnMux.classList.toggle('active', !!enabled);
            btnDirect.classList.toggle('active', !enabled);
        }
        if (toggle) toggle.checked = !!enabled;
        if (pill) {
            pill.className = 'url-pill ' + (enabled ? 'online' : 'active');
            pill.innerText = enabled ? 'Smart Relay ON' : 'Direct 1:1';
        }
        if (label) {
            label.innerText = enabled ? 'Smart Relay Enabled' : 'Direct 1:1 Mode';
            label.style.color = enabled ? 'var(--success)' : 'var(--text-primary)';
        }
        if (engine) {
            engine.innerHTML = enabled
                ? `<span class="status-dot" style="background:var(--color-primary);"></span> Smart Shared Relay`
                : `<span class="status-dot" style="background:var(--success);"></span> Direct 1:1 Pass-Through`;
        }
    }

    function updatePassOriginalUaUI(passOriginal) {
        const toggle = document.getElementById('passOriginalUaToggle');
        const pill = document.getElementById('uaStatusPill');
        const label = document.getElementById('uaToggleLabel');

        if (toggle) toggle.checked = !!passOriginal;
        if (pill) {
            pill.className = 'url-pill ' + (passOriginal ? 'online' : '');
            pill.innerText = passOriginal ? 'Forward Client UA' : 'Masquerade (IPTVSmartersPro)';
        }
        if (label) {
            label.innerText = passOriginal ? 'Client UA Forwarded' : 'Masquerade UA';
            label.style.color = passOriginal ? 'var(--info)' : 'var(--text-primary)';
        }
    }

    async function setStreamRelayMode(enabled) {
        try {
            const res = await fetch('/admin/api/stream-relay', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ enabled })
            });
            const data = await res.json();
            if (res.ok) {
                showToast(data.message || (enabled ? 'Shared Multiplexing active' : 'Direct 1:1 streaming active'), 'success');
                updateStreamRelayUI(enabled);
                loadStreams();
            } else {
                showToast(data.error || 'Failed updating streaming mode', 'error');
            }
        } catch (e) {
            showToast('Network error: ' + e.message, 'error');
        }
    }

    async function toggleStreamRelayMode() {
        const toggle = document.getElementById('streamRelayToggle');
        const enabled = toggle ? toggle.checked : true;
        setStreamRelayMode(enabled);
    }

    async function togglePassOriginalUa() {
        const toggle = document.getElementById('passOriginalUaToggle');
        const passOriginal = toggle.checked;
        try {
            const res = await fetch('/admin/api/user-agent-settings', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ pass_original_ua: passOriginal })
            });
            const data = await res.json();
            if (res.ok) {
                showToast(data.message || 'User-Agent setting updated', 'success');
                updatePassOriginalUaUI(passOriginal);
            } else {
                toggle.checked = !passOriginal;
                showToast(data.error || 'Failed updating User-Agent setting', 'error');
            }
        } catch (e) {
            toggle.checked = !passOriginal;
            showToast('Network error: ' + e.message, 'error');
        }
    }

    async function loadStreams() {
        try {
            const res = await fetch('/admin/api/streams');
            if (!res.ok) throw new Error('HTTP ' + res.status);
            const data = await res.json();
            state.streams = data.streams || [];
            state.relays = data.relays || [];

            const badge = document.getElementById('streamsBadge');
            const statStreams = document.getElementById('statTotalStreams');
            const statRelayCh = document.getElementById('statRelayChannels');

            const totalActive = (state.streams.length || 0) + (data.total_relay_viewers || 0);
            state.activeStreamCount = totalActive;
            if (badge) badge.innerText = totalActive;
            if (statStreams) statStreams.innerText = totalActive;
            if (statRelayCh) statRelayCh.innerText = state.relays.length || 0;
            updateProviderStreamBadges();

            updateStreamRelayUI(data.relay_enabled);
            updatePassOriginalUaUI(data.pass_original_ua);

            renderStreams(data.relay_enabled);
        } catch (e) {
            console.error('Error loading streams:', e);
            document.getElementById('streamsListContainer').innerHTML = `
                <div class="status-callout error">
                    Failed to load active streams: ${escapeHtml(e.message)}
                </div>
            `;
        }
    }

    function buildStreamMediaHtml(iconUrl, thumbClass, fallbackIconName) {
        const raw = String(iconUrl || '').trim();
        if (!raw) {
            return `<span class="stream-media-fallback ${thumbClass}">${icon(fallbackIconName, 16)}</span>`;
        }
        const isHttpOnHttps = window.location.protocol === 'https:' && /^http:\/\//i.test(raw);
        const proxied = `/admin/api/media-proxy?url=${encodeURIComponent(raw)}`;
        const initialSrc = isHttpOnHttps ? proxied : raw;
        const retryAttr = isHttpOnHttps ? '' : ` data-proxy-src="${escapeHtml(proxied)}"`;
        return `<img class="stream-media-thumb ${thumbClass}" src="${escapeHtml(initialSrc)}"${retryAttr} alt="" loading="lazy" referrerpolicy="no-referrer" onerror="handleStreamMediaError(this)"><span class="stream-media-fallback ${thumbClass}" style="display:none;">${icon(fallbackIconName, 16)}</span>`;
    }

    function handleStreamMediaError(img) {
        if (!img) return;
        const proxySrc = img.getAttribute('data-proxy-src');
        if (proxySrc && !img.dataset.proxyTried) {
            img.dataset.proxyTried = '1';
            img.src = proxySrc;
            return;
        }
        img.style.display = 'none';
        if (img.nextElementSibling) {
            img.nextElementSibling.style.display = 'inline-flex';
        }
    }

    function renderStreams(relayEnabled) {
        const container = document.getElementById('streamsListContainer');
        const hasDirect = state.streams && state.streams.length > 0;
        const hasRelays = state.relays && state.relays.length > 0;

        if (!hasDirect && !hasRelays) {
            const desc = relayEnabled
                ? 'Smart Shared Relay is active. When multiple devices watch the same channel, it will be automatically multiplexed into 1 upstream connection here.'
                : 'Direct 1:1 Pass-Through mode is active. Streams connect directly with maximum speed and zero buffering.';
            container.innerHTML = `
                <div class="empty-state">
                    <div class="empty-state-icon">${icon(relayEnabled ? 'radio' : 'zap', 24)}</div>
                    <div class="empty-state-title">No Active Streams</div>
                    <p class="subtitle" style="max-width:560px; margin:0 auto;">${desc}</p>
                </div>
            `;
            return;
        }

        let html = '';

        if (hasRelays) {
            html += `
                <div style="margin-bottom:var(--space-6);">
                    <h3 class="section-title" style="font-size:var(--text-card-title); margin-bottom:var(--space-3);">
                        ${icon('radio', 17, 'icon-accent')}
                        <span>Multiplexed Live Channels (${state.relays.length})</span>
                        <span class="url-pill online">Saving Upstream Connections</span>
                    </h3>
                    <div class="table-responsive desktop-only">
                        <table class="url-list-table">
                            <thead>
                                <tr>
                                    <th>Channel Stream Key</th>
                                    <th>Active Viewers</th>
                                    <th>Client IPs Sharing Stream</th>
                                    <th>Duration</th>
                                    <th>Status</th>
                                    <th style="text-align:right;">Action</th>
                                </tr>
                            </thead>
                            <tbody>
            `;
            state.relays.forEach(r => {
                const ips = (r.client_ips || []).join(', ') || 'Direct';
                html += `
                    <tr>
                        <td><strong class="mono" style="color:var(--color-primary-text);">${escapeHtml(r.key || r.url)}</strong></td>
                        <td><span class="url-pill online">${r.viewers} viewer${r.viewers > 1 ? 's' : ''} (1 upstream)</span></td>
                        <td><code>${escapeHtml(ips)}</code></td>
                        <td><span>${escapeHtml(r.duration || '0s')}</span></td>
                        <td><span class="url-pill online"><span class="status-dot" style="background:var(--success);"></span> Multiplexed</span></td>
                        <td style="text-align:right;">
                            <button type="button" class="btn btn-secondary btn-sm" onclick="StreamInspector.inspectRelay('${escapeJs(r.key || r.url)}')">
                                ${icon('play', 13)} <span>Inspect</span>
                            </button>
                        </td>
                    </tr>
                `;
            });
            html += `</tbody></table></div>
                    <div class="stream-cards-grid mobile-only">`;
            state.relays.forEach(r => {
                const ips = (r.client_ips || []).join(', ') || 'Direct';
                html += `
                    <div class="stream-card-item">
                        <div class="stream-card-header">
                            <strong class="mono" style="color:var(--color-primary-text); word-break:break-all;">${escapeHtml(r.key || r.url)}</strong>
                            <span class="url-pill online">${r.viewers} viewer${r.viewers > 1 ? 's' : ''}</span>
                        </div>
                        <div class="stream-card-meta">
                            <div class="stream-card-meta-row"><span>IPs</span><code style="word-break:break-all;">${escapeHtml(ips)}</code></div>
                            <div class="stream-card-meta-row"><span>Duration</span><strong>${escapeHtml(r.duration || '0s')}</strong></div>
                        </div>
                        <div style="margin-top:var(--space-3); display:flex; justify-content:flex-end;">
                            <button type="button" class="btn btn-secondary btn-sm" onclick="StreamInspector.inspectRelay('${escapeJs(r.key || r.url)}')">
                                ${icon('play', 13)} <span>Inspect</span>
                            </button>
                        </div>
                    </div>
                `;
            });
            html += `</div></div>`;
        }

        if (hasDirect) {
            html += `
                <div>
                    <h3 class="section-title" style="font-size:var(--text-card-title); margin-bottom:var(--space-3);">
                        ${icon('tv', 17, 'icon-accent')}
                        <span>Active Player Sessions (${state.streams.length})</span>
                    </h3>
                    <div class="table-responsive desktop-only">
                        <table class="url-list-table">
                            <thead>
                                <tr>
                                    <th>User Account</th>
                                    <th>Client IP</th>
                                    <th class="stream-media-col">Media</th>
                                    <th>Channel / Stream URI</th>
                                    <th>Duration</th>
                                    <th>Status</th>
                                    <th style="text-align:right;">Action</th>
                                </tr>
                            </thead>
                            <tbody>
            `;
            let cardsHtml = `<div class="stream-cards-grid mobile-only">`;
            state.streams.forEach(s => {
                const rawType = String(s.stream_type || '').toLowerCase();
                const streamType = rawType === 'movie' || rawType === 'series' ? rawType : 'live';
                const isPoster = streamType === 'movie' || streamType === 'series';
                const thumbClass = isPoster ? 'poster' : 'logo';
                const typeLabel = streamType === 'movie' ? 'Movie' : (streamType === 'series' ? 'Series' : 'Live TV');
                const fallbackIconName = streamType === 'movie' ? 'film' : (streamType === 'series' ? 'clapperboard' : 'tv');
                const mediaHtml = buildStreamMediaHtml(s.icon, thumbClass, fallbackIconName);

                const primaryTitle = s.channel_name || s.stream_url || s.stream_id || 'Active Stream';
                const subtitleHtml = s.program_title
                    ? `<div class="stream-program-subtitle">${escapeHtml(s.program_title)}</div>`
                    : '';
                const uriHtml = s.channel_name && (s.stream_url || s.stream_id)
                    ? `<div class="mono stream-uri-small">${escapeHtml(s.stream_url || s.stream_id || '')}</div>`
                    : '';
                const chanDisplay = `
                    <div class="stream-info-head">
                        <span class="stream-type-badge ${streamType}">${typeLabel}</span>
                        <span style="font-weight:600; color:var(--text-primary);">${escapeHtml(primaryTitle)}</span>
                    </div>
                    ${subtitleHtml}
                    ${uriHtml}
                `;
                const chanAttr = escapeJs(s.channel_name || '');

                html += `
                    <tr>
                        <td><strong style="color:var(--text-primary); display:inline-flex; align-items:center; gap:6px;">${icon('user', 14, 'icon-accent')} ${escapeHtml(s.username || 'Direct')}</strong></td>
                        <td><code>${escapeHtml(s.ip || 'Unknown')}</code></td>
                        <td class="stream-media-col">${mediaHtml}</td>
                        <td>${chanDisplay}</td>
                        <td><span>${escapeHtml(s.duration || '0s')}</span></td>
                        <td><span class="url-pill online"><span class="status-dot" style="background:var(--success);"></span> Streaming</span></td>
                        <td style="text-align:right;">
                            <button type="button" class="btn btn-secondary btn-sm" onclick="StreamInspector.inspectDirect('${escapeJs(s.stream_url || s.stream_id || '')}', '${escapeJs(s.username || '')}', '${chanAttr}')">
                                ${icon('play', 13)} <span>Inspect</span>
                            </button>
                        </td>
                    </tr>
                `;
                cardsHtml += `
                    <div class="stream-card-item">
                        <div class="stream-card-header">
                            <strong style="color:var(--text-primary); display:inline-flex; align-items:center; gap:6px;">${icon('user', 14, 'icon-accent')} ${escapeHtml(s.username || 'Direct')}</strong>
                            <div style="display:flex; align-items:center; gap:8px;">
                                <span class="url-pill online"><span class="status-dot" style="background:var(--success);"></span> Streaming</span>
                                <button type="button" class="btn btn-secondary btn-sm" onclick="StreamInspector.inspectDirect('${escapeJs(s.stream_url || s.stream_id || '')}', '${escapeJs(s.username || '')}', '${chanAttr}')">${icon('play', 13)}</button>
                            </div>
                        </div>
                        <div class="stream-card-meta">
                            <div class="stream-card-meta-row"><span>Client IP</span><code>${escapeHtml(s.ip || 'Unknown')}</code></div>
                            <div class="stream-card-meta-row" style="align-items:center; gap:10px;">${mediaHtml}<div style="flex:1; min-width:0;">${chanDisplay}</div></div>
                            <div class="stream-card-meta-row"><span>Duration</span><span>${escapeHtml(s.duration || '0s')}</span></div>
                        </div>
                    </div>
                `;
            });
            html += `</tbody></table></div>` + cardsHtml + `</div>`;
        }

        container.innerHTML = html;
    }

    function toggleStreamAutoRefresh() {
        const cb = document.getElementById('streamAutoRefreshCb');
        if (streamRefreshTimer) {
            clearInterval(streamRefreshTimer);
            streamRefreshTimer = null;
        }
        if (cb && cb.checked) {
            streamRefreshTimer = setInterval(() => {
                if (state.currentTab === 'streams') {
                    loadStreams();
                }
            }, 5000);
        }
    }

    // =========================================================
    // 8. VPN / SOCKS5 & GLUETUN SIDECAR
    // =========================================================
    async function loadVpnProxy() {
        try {
            const res = await fetch('/admin/api/vpn-proxy');
            if (!res.ok) throw new Error('Failed to load proxy settings');
            const data = await res.json();
            const s = data.settings || {};

            document.getElementById('vpnEnabledCb').checked = s.enabled === true;
            document.getElementById('vpnTypeInput').value = s.type || 'socks5';
            document.getElementById('vpnHostInput').value = s.host || '';
            document.getElementById('vpnPortInput').value = s.port || 1080;
            document.getElementById('vpnUserInput').value = s.username || '';
            document.getElementById('vpnPassInput').value = s.password || '';
            document.getElementById('vpnCustomUrlInput').value = s.custom_url || '';

            const badge = document.getElementById('vpnBadge');
            const statusBadge = document.getElementById('vpnStatusBadge');
            const statusSub = document.getElementById('vpnStatusSub');

            const pipeHost = document.getElementById('pipelineHostIp');
            const pipeProxy = document.getElementById('pipelineProxyStatus');
            const pipeIcon = document.getElementById('pipelineProxyIcon');
            const pipeExit = document.getElementById('pipelineExitIp');

            if (pipeHost) pipeHost.innerText = window.location.hostname || 'VPS Host';

            if (data.active) {
                badge.innerText = 'ON';
                badge.className = 'badge badge-green';
                statusBadge.className = 'status-badge online';
                statusBadge.innerHTML = '<span class="status-dot"></span> Active';
                if (s.host && (s.host.includes('gluetun') || s.port === 8888)) {
                    const titleEl = document.getElementById('vpnStatusTitle');
                    if (titleEl) titleEl.innerText = 'VPN Protected (Gluetun Sidecar)';
                    statusSub.innerText = 'All streams routed through Gluetun (Unlimited concurrent connections)';
                    if (pipeProxy) pipeProxy.innerText = 'Gluetun (Port 8888)';
                    if (pipeIcon) pipeIcon.innerHTML = icon('shield', 20);
                    if (pipeExit) pipeExit.innerText = 'VPN Protected Exit';
                } else {
                    const titleEl = document.getElementById('vpnStatusTitle');
                    if (titleEl) titleEl.innerText = 'SOCKS5 Proxy Configuration';
                    statusSub.innerText = `Routing through ${s.host || 'custom proxy'}:${s.port || 1080}`;
                    if (pipeProxy) pipeProxy.innerText = `${s.host || 'SOCKS5'}:${s.port || 1080}`;
                    if (pipeIcon) pipeIcon.innerHTML = icon('shield', 20);
                    if (pipeExit) pipeExit.innerText = 'Proxy Protected Exit';
                }
            } else {
                badge.innerText = 'OFF';
                badge.className = 'badge';
                statusBadge.className = 'status-badge';
                statusBadge.innerHTML = '<span class="status-dot"></span> Disabled (Direct)';
                const titleEl = document.getElementById('vpnStatusTitle');
                if (titleEl) titleEl.innerText = 'SOCKS5 Proxy Configuration';
                statusSub.innerText = 'Traffic connects directly without proxy';
                if (pipeProxy) pipeProxy.innerText = 'Direct (No Proxy)';
                if (pipeIcon) pipeIcon.innerHTML = icon('zap', 20);
                if (pipeExit) pipeExit.innerText = 'Direct VPS Public IP';
            }

            checkGluetunStatus();
            const gluetunUserEl = document.getElementById('gluetunUserInput');
            if (gluetunUserEl && !gluetunUserEl.value && s.username) {
                gluetunUserEl.value = s.username;
            }
            const gluetunPassEl = document.getElementById('gluetunPassInput');
            if (gluetunPassEl && !gluetunPassEl.value && s.password) {
                gluetunPassEl.value = s.password;
            }
        } catch (e) {
            console.error('Error loading VPN proxy:', e);
        }
        if (!document.getElementById('vpnHelpContent').innerHTML.trim()) {
            switchVpnHelp('nord');
        }
    }

    const vpnHelpDocs = {
        nord: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">NordVPN (Recommended Choice - Fast &amp; Reliable)</div>
            NordVPN provides fast, high-bandwidth SOCKS5 servers specifically optimized for streaming media without installing anything on your VPS.
            <ol style="margin:8px 0 0 20px; padding:0; line-height:1.65;">
                <li>Log in to your <a href="https://my.nordaccount.com/" target="_blank" rel="noopener">Nord Account Dashboard</a>.</li>
                <li>Go to <strong>Services</strong> &rarr; <strong>NordVPN</strong> &rarr; <strong>Manual Setup</strong> (or <strong>Service Credentials</strong>).</li>
                <li>Copy your generated <strong>Username</strong> and <strong>Password</strong> (these are unique service credentials, <em>not</em> your login email).</li>
                <li>Select preset <strong>Sweden (se.socks.nordhold.net:1080)</strong>, paste credentials, and click <strong>Save &amp; Apply Proxy</strong>.</li>
            </ol>
        `,
        pia: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">Private Internet Access (PIA) SOCKS5</div>
            PIA provides a dedicated SOCKS5 proxy in the Netherlands with unlimited bandwidth and high concurrency.
            <ol style="margin:8px 0 0 20px; padding:0; line-height:1.65;">
                <li>Log in to your <a href="https://www.privateinternetaccess.com/pages/client-sign-in" target="_blank" rel="noopener">PIA Client Control Panel</a>.</li>
                <li>Scroll down to <strong>Generate PPTP/L2TP/SOCKS Username and Password</strong>.</li>
                <li>Click <strong>Generate</strong>. Note your SOCKS username (starts with <code>x</code>) and password.</li>
                <li>Select preset <strong>Private Internet Access (PIA) - Netherlands</strong> (<code>proxy-nl.privateinternetaccess.com:1080</code>), enter credentials, and save.</li>
            </ol>
        `,
        torguard: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">TorGuard Proxy Service</div>
            TorGuard provides specialized streaming SOCKS5 proxies and dedicated IP options.
            <ol style="margin:8px 0 0 20px; padding:0; line-height:1.65;">
                <li>Log in to your <a href="https://torguard.net/clientarea.php" target="_blank" rel="noopener">TorGuard Client Area</a>.</li>
                <li>Go to <strong>My Services</strong> &rarr; select your proxy/VPN package &rarr; <strong>Manage Credentials</strong>.</li>
                <li>Set or copy your <strong>Proxy Username &amp; Password</strong>.</li>
                <li>Select preset <strong>TorGuard - SOCKS5</strong> (<code>proxy.torguard.org:1080</code>), enter credentials, and save.</li>
            </ol>
        `,
        ipvanish: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">IPVanish SOCKS5 Proxy</div>
            IPVanish includes SOCKS5 proxy access with every active VPN subscription.
            <ol style="margin:8px 0 0 20px; padding:0; line-height:1.65;">
                <li>Log into your <a href="https://account.ipvanish.com/" target="_blank" rel="noopener">IPVanish Account Dashboard</a>.</li>
                <li>Select preset <strong>IPVanish - SOCKS5</strong> (<code>socks.ipvanish.com:1080</code>).</li>
                <li>Enter your standard IPVanish account username and password.</li>
                <li>Click <strong>Test Proxy &amp; Check IP</strong> to confirm connection, then save.</li>
            </ol>
        `,
        windscribe: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">Windscribe SOCKS5 Proxy</div>
            Windscribe Pro accounts include SOCKS5 proxy access across global locations.
            <ol style="margin:8px 0 0 20px; padding:0; line-height:1.65;">
                <li>Log in to your <a href="https://windscribe.com/myaccount" target="_blank" rel="noopener">Windscribe Account</a>.</li>
                <li>Navigate to <strong>Account Settings</strong> &rarr; <strong>SOCKS5 Credentials</strong> to view your unique username and password.</li>
                <li>Select preset <strong>Windscribe - SOCKS5</strong> (<code>socks5.windscribe.com:1080</code>), enter credentials, and save.</li>
            </ol>
        `,
        gluetun: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">Mullvad / ProtonVPN / Surfshark via Gluetun Sidecar</div>
            Use <a href="https://github.com/qdm12/gluetun" target="_blank" rel="noopener">Gluetun</a> as a Docker sidecar to turn any VPN into a local proxy.
            <pre class="neu-inset-box mono" style="margin:10px 0; font-size:var(--text-label); overflow-x:auto;">services:
  gluetun:
    image: qmcgaw/gluetun
    cap_add: [NET_ADMIN]
    environment:
      - VPN_SERVICE_PROVIDER=mullvad
      - VPN_TYPE=wireguard</pre>
        `,
        custom: `
            <div style="font-weight:600; color:var(--color-primary-text); margin-bottom:6px;">Self-Hosted or Custom Proxies</div>
            You can use any standard SOCKS5 or HTTP/HTTPS proxy (Dante, Squid, Shadowsocks, Xray, or remote VPS).
        `
    };

    function switchVpnHelp(provider) {
        const container = document.getElementById('vpnHelpContent');
        if (!container) return;
        container.innerHTML = vpnHelpDocs[provider] || vpnHelpDocs.nord;

        document.querySelectorAll('#vpnHelpTabs .group-pill').forEach(btn => {
            btn.classList.remove('active');
        });
        const activeBtn = document.getElementById(`vtab-${provider}`);
        if (activeBtn) activeBtn.classList.add('active');
    }

    function applyVpnPreset() {
        const selElem = document.getElementById('vpnPresetSelect') || document.getElementById('nordPresetSelect');
        if (!selElem) return;
        const sel = selElem.value;
        if (!sel) return;

        const [host, port] = sel.split(':');
        document.getElementById('vpnHostInput').value = host;
        document.getElementById('vpnPortInput').value = port || 1080;
        document.getElementById('vpnTypeInput').value = 'socks5';
        document.getElementById('vpnEnabledCb').checked = true;

        const userInp = document.getElementById('vpnUserInput');
        const passInp = document.getElementById('vpnPassInput');

        if (sel.includes('gluetun') || sel.includes('127.0.0.1')) {
            userInp.placeholder = 'Not required for local sidecar';
            passInp.placeholder = 'Not required for local sidecar';
            switchVpnHelp('gluetun');
        } else if (sel.includes('nordhold')) {
            userInp.placeholder = 'NordVPN Service Username (not email)';
            passInp.placeholder = 'NordVPN Service Password';
            switchVpnHelp('nord');
        } else if (sel.includes('privateinternetaccess')) {
            userInp.placeholder = 'PIA SOCKS5 Username (starts with x)';
            passInp.placeholder = 'PIA SOCKS5 Password';
            switchVpnHelp('pia');
        } else if (sel.includes('torguard')) {
            userInp.placeholder = 'TorGuard Proxy Username';
            passInp.placeholder = 'TorGuard Proxy Password';
            switchVpnHelp('torguard');
        } else if (sel.includes('ipvanish')) {
            userInp.placeholder = 'IPVanish Account Username';
            passInp.placeholder = 'IPVanish Account Password';
            switchVpnHelp('ipvanish');
        } else if (sel.includes('windscribe')) {
            userInp.placeholder = 'Windscribe SOCKS5 Username';
            passInp.placeholder = 'Windscribe SOCKS5 Password';
            switchVpnHelp('windscribe');
        }
    }

    function applyNordPreset() { applyVpnPreset(); }

    function toggleVpnPassVisibility() { togglePasswordVisibility('vpnPassInput'); }
    function toggleVpnUserVisibility() { togglePasswordVisibility('vpnUserInput'); }

    async function saveVpnProxy() {
        const btn = document.getElementById('saveVpnBtn');
        const oldHtml = btn.innerHTML;
        btn.disabled = true;
        btn.innerHTML = '<span class="spinner" style="width:13px; height:13px;"></span> Saving...';

        const payload = {
            enabled: document.getElementById('vpnEnabledCb').checked,
            type: document.getElementById('vpnTypeInput').value,
            host: document.getElementById('vpnHostInput').value.trim(),
            port: parseInt(document.getElementById('vpnPortInput').value, 10) || 1080,
            username: document.getElementById('vpnUserInput').value.trim(),
            password: document.getElementById('vpnPassInput').value.trim(),
            custom_url: document.getElementById('vpnCustomUrlInput').value.trim()
        };

        try {
            const res = await fetch('/admin/api/vpn-proxy', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            if (!res.ok) {
                const err = await res.json();
                throw new Error(err.error || 'Failed to save VPN proxy settings');
            }
            showToast('VPN/SOCKS5 settings saved and applied!', 'success');
            await loadVpnProxy();
        } catch (e) {
            showToast('Error saving VPN proxy: ' + e.message, 'error');
        } finally {
            btn.disabled = false;
            btn.innerHTML = oldHtml;
        }
    }

    async function testVpnProxy() {
        const btn = document.getElementById('testVpnBtn');
        const oldHtml = btn.innerHTML;
        const resBox = document.getElementById('vpnTestResultContainer');
        btn.disabled = true;
        btn.innerHTML = '<span class="spinner" style="width:13px; height:13px;"></span> Testing...';
        resBox.style.display = 'block';
        resBox.className = 'status-callout info';
        resBox.innerHTML = 'Connecting through proxy to check outbound IP and latency...';

        const payload = {
            enabled: true,
            type: document.getElementById('vpnTypeInput').value,
            host: document.getElementById('vpnHostInput').value.trim(),
            port: parseInt(document.getElementById('vpnPortInput').value, 10) || 1080,
            username: document.getElementById('vpnUserInput').value.trim(),
            password: document.getElementById('vpnPassInput').value.trim(),
            custom_url: document.getElementById('vpnCustomUrlInput').value.trim()
        };

        try {
            const res = await fetch('/admin/api/vpn-proxy/test', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            const data = await res.json();
            if (data.online) {
                resBox.className = 'status-callout success';
                resBox.innerHTML = `<strong>Success!</strong> Proxy connected cleanly.<br>Outbound Public IP: <code style="font-weight:700;">${escapeHtml(data.ip)}</code> (Latency: ${data.latency}ms)`;
                showToast(`Proxy Online! IP: ${data.ip}`, 'success');
                const pipeExit = document.getElementById('pipelineExitIp');
                if (pipeExit && data.ip) pipeExit.innerText = data.ip;
            } else {
                resBox.className = 'status-callout error';
                resBox.innerHTML = `<strong>Connection Failed:</strong> ${escapeHtml(data.error || 'Unable to connect to proxy')}`;
                showToast('Proxy test failed', 'error');
            }
        } catch (e) {
            resBox.className = 'status-callout error';
            resBox.innerHTML = `<strong>Error:</strong> ${escapeHtml(e.message)}`;
        } finally {
            btn.disabled = false;
            btn.innerHTML = oldHtml;
        }
    }

    let gluetunLogTimer = null;

    function restoreCachedGluetunCreds() {
        try {
            const u = localStorage.getItem('iptv_gluetun_username');
            const p = localStorage.getItem('iptv_gluetun_password');
            const uEl = document.getElementById('gluetunUserInput');
            const pEl = document.getElementById('gluetunPassInput');
            if (u && uEl && !uEl.value) uEl.value = u;
            if (p && pEl && !pEl.value) pEl.value = p;
        } catch(e){}
    }

    document.addEventListener('input', (e) => {
        if (e.target && e.target.id === 'gluetunUserInput') {
            e.target.dataset.userEdited = 'true';
            try { localStorage.setItem('iptv_gluetun_username', e.target.value.trim()); } catch(err){}
        }
        if (e.target && e.target.id === 'gluetunPassInput') {
            e.target.dataset.userEdited = 'true';
            try { localStorage.setItem('iptv_gluetun_password', e.target.value.trim()); } catch(err){}
        }
    });

    async function checkGluetunStatus(manualRefresh = false) {
        restoreCachedGluetunCreds();
        const badge = document.getElementById('gluetunStatusBadge');
        const runningBanner = document.getElementById('gluetunRunningBanner');
        const logsBtn = document.getElementById('gluetunLogsBtn');
        const deployBtn = document.getElementById('deployGluetunBtn');

        if (manualRefresh && badge) {
            badge.innerHTML = '<span class="spinner" style="width:10px; height:10px;"></span> Checking...';
        }

        try {
            const res = await fetch('/admin/api/gluetun/status');
            if (!res.ok) throw new Error('Failed to query Gluetun status');
            const data = await res.json();

            if (data.username) {
                const uEl = document.getElementById('gluetunUserInput');
                if (uEl && (!uEl.value || !uEl.dataset.userEdited)) uEl.value = data.username;
                try { localStorage.setItem('iptv_gluetun_username', data.username); } catch(e){}
            }
            if (data.password) {
                const pEl = document.getElementById('gluetunPassInput');
                if (pEl && (!pEl.value || !pEl.dataset.userEdited)) pEl.value = data.password;
                try { localStorage.setItem('iptv_gluetun_password', data.password); } catch(e){}
            }
            if (data.provider) {
                const provEl = document.getElementById('gluetunProviderSelect');
                if (provEl) provEl.value = data.provider.toLowerCase();
            }
            if (data.country) {
                const cEl = document.getElementById('gluetunCountrySelect');
                if (cEl) cEl.value = data.country;
            }
            if (data.vpn_type) {
                const protoEl = document.getElementById('gluetunProtocolSelect');
                if (protoEl) {
                    protoEl.value = data.vpn_type.toLowerCase();
                    onGluetunProtocolChange();
                }
            }

            if (!data.supported) {
                if (badge) {
                    badge.className = 'status-badge';
                    badge.innerHTML = '<span class="status-dot"></span> Docker Socket Not Mounted';
                }
                return;
            }

            if (data.installed && data.running) {
                if (badge) {
                    badge.className = 'status-badge online';
                    badge.innerHTML = '<span class="status-dot"></span> Active &amp; Connected';
                }
                if (runningBanner) runningBanner.style.display = 'block';
                if (logsBtn) logsBtn.style.display = 'inline-flex';
                const provEl = document.getElementById('gluetunActiveProvider');
                if (provEl) provEl.innerText = data.provider ? data.provider.toUpperCase() : 'VPN';
                const cEl = document.getElementById('gluetunActiveCountry');
                if (cEl) cEl.innerText = data.country || 'Default';
                if (deployBtn) deployBtn.innerHTML = `${icon('refresh-cw', 15)} <span>Redeploy / Update Gluetun</span>`;
            } else if (data.installed) {
                if (badge) {
                    badge.className = 'status-badge error';
                    badge.innerHTML = '<span class="status-dot"></span> Stopped';
                }
                if (runningBanner) runningBanner.style.display = 'none';
                if (logsBtn) logsBtn.style.display = 'inline-flex';
                if (deployBtn) deployBtn.innerHTML = `${icon('zap', 15)} <span>Start / Deploy Gluetun</span>`;
            } else {
                if (badge) {
                    badge.className = 'status-badge';
                    badge.innerHTML = '<span class="status-dot"></span> Not Deployed';
                }
                if (runningBanner) runningBanner.style.display = 'none';
                if (logsBtn) logsBtn.style.display = 'none';
                if (deployBtn) deployBtn.innerHTML = `${icon('zap', 15)} <span>1-Click Deploy &amp; Connect Gluetun</span>`;
            }
        } catch (e) {
            console.error('Error checking Gluetun status:', e);
        }
    }

    function syncCredsToGluetun() {
        const socksUser = document.getElementById('vpnUserInput').value.trim();
        const socksPass = document.getElementById('vpnPassInput').value.trim();
        if (socksUser) {
            document.getElementById('gluetunUserInput').value = socksUser;
            try { localStorage.setItem('iptv_gluetun_username', socksUser); } catch(e){}
        }
        if (socksPass) {
            document.getElementById('gluetunPassInput').value = socksPass;
            try { localStorage.setItem('iptv_gluetun_password', socksPass); } catch(e){}
        }
        showToast('Credentials copied to Gluetun form', 'success');
    }

    function toggleGluetunPassVisibility() { togglePasswordVisibility('gluetunPassInput'); }

    function onGluetunProtocolChange() {
        const proto = document.getElementById('gluetunProtocolSelect').value;
        const openvpnCreds = document.getElementById('gluetunOpenVpnCreds');
        const wgCreds = document.getElementById('gluetunWireguardCreds');
        if (proto === 'wireguard') {
            openvpnCreds.style.display = 'none';
            wgCreds.style.display = 'grid';
        } else {
            openvpnCreds.style.display = 'grid';
            wgCreds.style.display = 'none';
        }
    }

    function onGluetunProviderChange() {}

    async function deployGluetun() {
        const btn = document.getElementById('deployGluetunBtn');
        const resultBox = document.getElementById('gluetunDeployResult');
        const provider = document.getElementById('gluetunProviderSelect').value;
        const vpnType = document.getElementById('gluetunProtocolSelect').value;
        const country = document.getElementById('gluetunCountrySelect').value;
        let username = document.getElementById('gluetunUserInput').value.trim();
        let password = document.getElementById('gluetunPassInput').value.trim();
        const wgKey = document.getElementById('gluetunWgKeyInput').value.trim();
        const wgAddr = document.getElementById('gluetunWgAddressInput').value.trim();

        if (!username) {
            try { username = localStorage.getItem('iptv_gluetun_username') || ''; } catch(e){}
            if (username && document.getElementById('gluetunUserInput')) document.getElementById('gluetunUserInput').value = username;
        }
        if (!password) {
            try { password = localStorage.getItem('iptv_gluetun_password') || ''; } catch(e){}
            if (password && document.getElementById('gluetunPassInput')) document.getElementById('gluetunPassInput').value = password;
        }

        const isRedeploy = btn && btn.innerHTML.includes('Redeploy');
        if (vpnType === 'openvpn' && (!username || !password) && !isRedeploy) {
            showToast('Please enter your VPN Service Username and Password (or click "Copy from below").', 'warning');
            return;
        }

        if (username) try { localStorage.setItem('iptv_gluetun_username', username); } catch(e){}
        if (password) try { localStorage.setItem('iptv_gluetun_password', password); } catch(e){}

        btn.disabled = true;
        btn.innerHTML = '<span class="spinner" style="width:14px; height:14px;"></span> Pulling &amp; Deploying Gluetun...';
        resultBox.style.display = 'block';
        resultBox.className = 'status-callout info';
        resultBox.innerHTML = 'Contacting Docker engine, pulling <code>qmcgaw/gluetun:latest</code>, and launching VPN sidecar...';

        const payload = {
            provider,
            vpn_type: vpnType,
            country,
            username,
            password,
            wireguard_private_key: wgKey,
            wireguard_addresses: wgAddr
        };

        try {
            const res = await fetch('/admin/api/gluetun/deploy', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'Failed deploying Gluetun');

            resultBox.className = 'status-callout success';
            resultBox.innerHTML = `<strong>Success!</strong> Gluetun sidecar is running.<br>${escapeHtml(data.message)}<br><span class="help-text">Tunnel handshake may take 5-10 seconds. Check logs or test connection below.</span>`;
            showToast('Gluetun deployed and active!', 'success');

            await checkGluetunStatus();
            await loadVpnProxy();
        } catch (e) {
            resultBox.className = 'status-callout error';
            resultBox.innerHTML = `<strong>Deployment Failed:</strong> ${escapeHtml(e.message)}`;
            showToast('Gluetun deployment failed', 'error');
        } finally {
            btn.disabled = false;
            btn.innerHTML = `${icon('zap', 15)} <span>1-Click Deploy &amp; Connect Gluetun</span>`;
        }
    }

    async function stopGluetun() {
        if (!confirm('Are you sure you want to stop Gluetun? Outbound IPTV proxy will be disabled.')) return;
        try {
            const res = await fetch('/admin/api/gluetun/stop', { method: 'POST' });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'Failed stopping Gluetun');
            showToast('Gluetun stopped', 'success');
            await checkGluetunStatus();
            await loadVpnProxy();
        } catch (e) {
            showToast('Error stopping Gluetun: ' + e.message, 'error');
        }
    }

    function openGluetunLogsModal() {
        const modal = document.getElementById('gluetunLogsModal');
        modal.style.display = 'flex';
        fetchGluetunLogs();
        if (gluetunLogTimer) clearInterval(gluetunLogTimer);
        gluetunLogTimer = setInterval(fetchGluetunLogs, 3000);
    }

    function closeGluetunLogsModal() {
        const modal = document.getElementById('gluetunLogsModal');
        modal.style.display = 'none';
        if (gluetunLogTimer) {
            clearInterval(gluetunLogTimer);
            gluetunLogTimer = null;
        }
    }

    async function fetchGluetunLogs() {
        const term = document.getElementById('gluetunLogsTerminal');
        if (!term) return;
        try {
            const res = await fetch('/admin/api/gluetun/logs?tail=150');
            if (!res.ok) throw new Error('Failed to fetch logs');
            const data = await res.json();
            if (data.lines && data.lines.length > 0) {
                term.innerText = data.lines.join('\n');
                term.scrollTop = term.scrollHeight;
            } else {
                term.innerText = data.error || 'No logs received yet...';
            }
        } catch (e) {
            term.innerText = 'Error loading logs: ' + e.message;
        }
    }

    // =========================================================
    // 9. VERSION CHECKER & UPDATES MODAL
    // =========================================================
    const UPDATE_REPO_SLUG = 'RussA10/IPTV-PROXY';
    const UPDATE_BRANCH = 'main';
    let latestUpdateCommand = 'cd ~/iptv-proxy && git pull origin main && docker compose up -d --build';
    let currentVersionInfo = null;
    let lastNotifiedUpdateCommit = '';

    async function enrichVersionWithBrowserFetch(data) {
        try {
            const repo = (data && data.repo) ? data.repo : UPDATE_REPO_SLUG;
            const branch = (data && data.branch) ? data.branch : UPDATE_BRANCH;
            const ghRes = await fetch(`https://api.github.com/repos/${repo}/commits?sha=${encodeURIComponent(branch)}&per_page=15`);
            if (!ghRes.ok) return;
            const ghList = await ghRes.json();
            if (!Array.isArray(ghList) || ghList.length === 0) return;

            const latestSHA = (ghList[0].sha || '').substring(0, 7);
            const current = (data.current_commit || '').substring(0, 7);

            data.latest_commit = latestSHA;
            data.latest_message = (ghList[0].commit && ghList[0].commit.message ? ghList[0].commit.message.split('\n')[0] : '');
            data.latest_date = ghList[0].commit && ghList[0].commit.author ? ghList[0].commit.author.date : '';

            let foundIdx = -1;
            for (let i = 0; i < ghList.length; i++) {
                const s = (ghList[i].sha || '').substring(0, 7);
                if (current && (s === current || ghList[i].sha.startsWith(current) || current.startsWith(s))) {
                    foundIdx = i;
                    break;
                }
            }

            if (foundIdx === 0) {
                data.pending_commits = [];
                data.behind_count = 0;
                data.is_up_to_date = true;
            } else if (foundIdx > 0) {
                data.pending_commits = ghList.slice(0, foundIdx).map(item => ({
                    sha: (item.sha || '').substring(0, 7),
                    message: (item.commit && item.commit.message ? item.commit.message.split('\n')[0] : ''),
                    date: item.commit && item.commit.author ? item.commit.author.date : ''
                }));
                data.behind_count = data.pending_commits.length;
                data.is_up_to_date = false;
            } else {
                data.pending_commits = ghList.map(item => ({
                    sha: (item.sha || '').substring(0, 7),
                    message: (item.commit && item.commit.message ? item.commit.message.split('\n')[0] : ''),
                    date: item.commit && item.commit.author ? item.commit.author.date : ''
                }));
                data.behind_count = data.pending_commits.length;
                data.is_up_to_date = false;
            }
            data.check_failed = false;
        } catch (_) {}
    }

    function updateHeaderBadgeUI(data, notifyIfNew = false) {
        if (!data || data.check_failed) {
            headerUpdateAvailable = false;
            headerUpdateTitle = 'Check for updates from GitHub';
            renderHeaderStatusBadge();
            return;
        }

        const branch = data.branch || UPDATE_BRANCH;
        if (data.is_up_to_date) {
            headerUpdateAvailable = false;
            headerUpdateTitle = `Running latest version (${data.current_commit || branch})`;
        } else if (data.behind_count > 0 || !data.is_up_to_date) {
            const count = data.behind_count || 1;
            headerUpdateAvailable = true;
            headerUpdateTitle = `${count} new update(s) available on GitHub (${data.current_commit || '?'} -> ${data.latest_commit || 'latest'})`;
            if (notifyIfNew && data.latest_commit && lastNotifiedUpdateCommit !== data.latest_commit) {
                lastNotifiedUpdateCommit = data.latest_commit;
                showToast(`Update available (${count} new commit${count > 1 ? 's' : ''}: ${data.latest_commit})`, 'info');
            }
        } else {
            headerUpdateAvailable = false;
            headerUpdateTitle = 'Check for updates from GitHub';
        }
        renderHeaderStatusBadge();
    }

    async function checkVersionStatus() {
        try {
            const res = await fetch('/admin/api/version', { cache: 'no-store' });
            if (!res.ok) return;
            const data = await res.json();
            currentVersionInfo = data;
            latestUpdateCommand = data.update_command || latestUpdateCommand;

            if (data.check_failed || !data.latest_commit || (data.is_up_to_date && !data.latest_message)) {
                await enrichVersionWithBrowserFetch(data);
            }

            updateHeaderBadgeUI(data, true);
        } catch (_) {}
    }

    async function openUpdateModal() {
        const modal = document.getElementById('updateModal');
        const body = document.getElementById('updateModalBody');
        const copyBtn = document.getElementById('copyUpdateCmdBtn');
        modal.style.display = 'flex';
        if (copyBtn) copyBtn.style.display = 'inline-flex';
        body.innerHTML = `
            <div class="loading-state">
                <span class="spinner" style="width:28px; height:28px;"></span>
                <div style="font-weight:600; color:var(--text-primary); margin-top:8px;">Checking GitHub repository...</div>
                <div class="subtitle">Comparing local commit with ${UPDATE_REPO_SLUG} (${UPDATE_BRANCH})</div>
            </div>
        `;

        try {
            const res = await fetch('/admin/api/version?refresh=1', { cache: 'no-store' });
            if (!res.ok) throw new Error('Failed to fetch version info');
            const data = await res.json();
            currentVersionInfo = data;
            latestUpdateCommand = data.update_command || latestUpdateCommand;

            if (data.check_failed || !data.latest_commit || (data.is_up_to_date && !data.latest_message)) {
                await enrichVersionWithBrowserFetch(data);
            }

            updateHeaderBadgeUI(data, false);

            const repoSlug = data.repo || UPDATE_REPO_SLUG;
            const branchName = data.branch || UPDATE_BRANCH;
            const checkFailed = !!data.check_failed || !data.latest_commit;
            const isUpToDate = !checkFailed && !!data.is_up_to_date;
            const pendingList = Array.isArray(data.pending_commits) ? data.pending_commits : [];
            const behindCount = data.behind_count || pendingList.length || 0;

            let changelogHtml = '';
            if (checkFailed) {
                changelogHtml = `
                    <div class="status-callout error" style="margin-top:0; margin-bottom:var(--space-4); display:flex; align-items:center; gap:12px;">
                        <span style="color:var(--danger); display:inline-flex;">${icon('alert-triangle', 20)}</span>
                        <div>
                            <strong>Unable to fetch latest commit from GitHub</strong><br>
                            <span class="help-text">${escapeHtml(data.error || 'GitHub API is temporarily unreachable or rate-limited. Retry in a moment.')}</span>
                        </div>
                    </div>
                `;
            } else if (!isUpToDate && pendingList.length > 0) {
                changelogHtml = `
                    <div style="margin-bottom:var(--space-4);">
                        <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:8px;">
                            <span class="group-nav-label">Commits in this update (${pendingList.length})</span>
                            <span class="help-text">Newest on top</span>
                        </div>
                        <div class="neu-inset-box" style="max-height:200px; overflow-y:auto; padding:8px 12px;">
                            ${pendingList.map(c => `
                                <div style="padding:8px 4px; border-bottom:1px solid var(--border-divider); font-size:var(--text-secondary);">
                                    <div style="display:flex; align-items:center; justify-content:space-between; gap:8px; margin-bottom:3px;">
                                        <a href="https://github.com/${repoSlug}/commit/${encodeURIComponent(c.sha)}" target="_blank" rel="noopener" class="mono" style="font-weight:600; font-size:var(--text-label);">
                                            #${escapeHtml(c.sha)}
                                        </a>
                                        ${c.date ? `<span class="help-text">${new Date(c.date).toLocaleDateString(undefined, {month:'short', day:'numeric', hour:'2-digit', minute:'2-digit'})}</span>` : ''}
                                    </div>
                                    <div style="color:var(--text-primary); line-height:1.4; word-break:break-word;">
                                        ${escapeHtml(c.message)}
                                    </div>
                                </div>
                            `).join('')}
                        </div>
                    </div>
                `;
            } else if (isUpToDate) {
                changelogHtml = `
                    <div class="status-callout success" style="margin-top:0; margin-bottom:var(--space-4); display:flex; align-items:center; gap:12px;">
                        <span style="color:var(--success); display:inline-flex;">${icon('check-circle-2', 22)}</span>
                        <div>
                            <strong>Your proxy is running the latest version!</strong><br>
                            <span class="help-text">You are up to date with the <code>${escapeHtml(branchName)}</code> branch.</span>
                        </div>
                    </div>
                `;
            }

            const statusPillHtml = checkFailed
                ? `<span class="url-pill offline">${icon('alert-triangle', 13)} Check failed</span>`
                : (isUpToDate
                    ? `<span class="url-pill online">${icon('check', 13)} Up to date</span>`
                    : `<span class="url-pill offline">${behindCount} update${behindCount > 1 ? 's' : ''} available</span>`);

            body.innerHTML = `
                <div class="neu-inset-box" style="display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:12px; margin-bottom:var(--space-4);">
                    <div>
                        <div class="pipeline-label">Installed Version</div>
                        <div class="mono" style="font-weight:600; color:var(--text-primary); margin-top:4px;">
                            Commit <code>${escapeHtml(data.current_commit || 'unknown')}</code>
                        </div>
                    </div>
                    <div style="color:var(--text-muted);">${icon('chevron-right', 18)}</div>
                    <div>
                        <div class="pipeline-label">Latest on GitHub (${escapeHtml(branchName)})</div>
                        <div class="mono" style="font-weight:600; color:var(--color-primary-text); margin-top:4px;">
                            Commit <code>${escapeHtml(data.latest_commit || 'unavailable')}</code>
                        </div>
                    </div>
                    <div>
                        ${statusPillHtml}
                    </div>
                </div>

                <div class="neu-card" style="margin-top:0; margin-bottom:var(--space-4); padding:10px 14px; display:flex; align-items:center; justify-content:space-between; font-size:var(--text-secondary);">
                    <div style="display:flex; align-items:center; gap:8px; color:var(--text-secondary);">
                        ${icon('globe', 15)}
                        <span>Source Repository:</span>
                        <a href="https://github.com/${repoSlug}" target="_blank" rel="noopener" style="font-weight:600;">${escapeHtml(repoSlug)}</a>
                    </div>
                    <a href="https://github.com/${repoSlug}/commits/${encodeURIComponent(branchName)}" target="_blank" rel="noopener" class="help-text">Commit History</a>
                </div>

                ${changelogHtml}

                <div class="neu-card" style="margin-top:0; margin-bottom:0;">
                    <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:8px;">
                        <span style="font-weight:600; color:var(--text-primary); display:flex; align-items:center; gap:8px;">
                            ${icon('terminal', 16, 'icon-accent')}
                            <span>Terminal Update Command</span>
                        </span>
                        <span class="help-text">Run in SSH / VPS</span>
                    </div>

                    <div class="neu-inset-box mono" style="font-size:var(--text-secondary); color:var(--info); word-break:break-all; user-select:all; cursor:pointer;" onclick="copyUpdateCommand(document.getElementById('modalCopyCmdBtn'))" title="Click to copy command">
                        ${escapeHtml(latestUpdateCommand)}
                    </div>

                    <div style="margin-top:12px;">
                        <button type="button" class="btn" id="modalCopyCmdBtn" onclick="copyUpdateCommand(this)" style="width:100%;">
                            ${icon('copy', 15)}
                            <span>Copy Terminal Command</span>
                        </button>
                    </div>

                    <div class="help-text" style="margin-top:10px;">
                        <strong>How to apply:</strong> Paste this command into your VPS terminal and press <strong>Enter</strong>. All your settings in <code>./data/</code> are preserved.
                    </div>
                </div>
            `;
        } catch (e) {
            body.innerHTML = `
                <div class="status-callout error" style="text-align:center;">
                    <p style="margin-bottom:12px;">Error checking version: ${escapeHtml(e.message)}</p>
                    <button type="button" class="btn btn-secondary btn-sm" onclick="openUpdateModal()">${icon('refresh-cw', 14)} Retry</button>
                </div>
            `;
        }
    }

    function closeUpdateModal() {
        document.getElementById('updateModal').style.display = 'none';
    }

    async function copyTextToClipboard(text, btnElement) {
        if (!text) return false;
        let success = false;

        if (window.isSecureContext && navigator.clipboard && navigator.clipboard.writeText) {
            try {
                await navigator.clipboard.writeText(text);
                success = true;
            } catch (_) {
                success = false;
            }
        }

        if (!success) {
            try {
                const textarea = document.createElement('textarea');
                textarea.value = text;
                textarea.setAttribute('readonly', '');
                textarea.style.position = 'fixed';
                textarea.style.top = '0';
                textarea.style.left = '-9999px';
                textarea.style.opacity = '0';
                document.body.appendChild(textarea);
                textarea.focus();
                textarea.select();
                textarea.setSelectionRange(0, textarea.value.length);
                success = document.execCommand('copy');
                document.body.removeChild(textarea);
            } catch (err) {
                console.error('execCommand copy error:', err);
                success = false;
            }
        }

        if (success) {
            showToast('Command copied to clipboard!', 'success');
            if (btnElement) {
                const origHtml = btnElement.innerHTML;
                btnElement.innerHTML = `${icon('check', 14)} <span>Copied!</span>`;
                setTimeout(() => {
                    btnElement.innerHTML = origHtml;
                }, 2200);
            }
            return true;
        } else {
            window.prompt('Copy command: Ctrl+C / Cmd+C, then Enter', text);
            return true;
        }
    }

    function copyUpdateCommand(btnElement) {
        copyTextToClipboard(latestUpdateCommand, btnElement);
    }

    // =========================================================
    // 10. CONTAINER LOGS VIEWER
    // =========================================================
    let logsAutoRefreshTimer = null;
    let logsRawText = '';
    let logsLines = [];

    async function fetchLogs() {
        const tailSelect = document.getElementById('logsTailSelect');
        const tail = tailSelect ? tailSelect.value : '100';
        const termTail = document.getElementById('termTailVal');
        if (termTail) termTail.textContent = tail;

        const termBody = document.getElementById('terminalBody');
        const badge = document.getElementById('logSourceBadge');
        const lastUpdated = document.getElementById('termLastUpdated');

        try {
            const res = await fetch(`/admin/api/logs?tail=${tail}`);
            if (!res.ok) throw new Error('HTTP ' + res.status);
            const data = await res.json();

            logsRawText = data.raw || '';
            logsLines = data.lines || [];

            if (badge) {
                if (data.source === 'docker') {
                    badge.className = 'status-badge online';
                    badge.textContent = `docker logs --tail ${tail} iptv-proxy`;
                } else {
                    badge.className = 'status-badge loading';
                    badge.textContent = `In-Memory Buffer (${tail} lines)`;
                }
            }

            if (lastUpdated) {
                lastUpdated.textContent = 'Updated: ' + new Date().toLocaleTimeString();
            }

            filterLogsView();
        } catch (e) {
            console.error('Error fetching logs:', e);
            if (termBody && logsLines.length === 0) {
                termBody.innerHTML = `<div class="log-line err" style="padding:1rem;">Failed to fetch container logs: ${escapeHtml(e.message)}</div>`;
            }
        }
    }

    function filterLogsView() {
        const filterInput = document.getElementById('logsFilterInput');
        const query = filterInput ? filterInput.value.toLowerCase().trim() : '';
        const termBody = document.getElementById('terminalBody');
        const stats = document.getElementById('logsStats');
        const autoScroll = document.getElementById('logsAutoScroll');

        if (!termBody) return;

        let filtered = logsLines;
        if (query) {
            filtered = logsLines.filter(line => line.toLowerCase().includes(query));
        }

        if (stats) {
            stats.textContent = `${filtered.length} of ${logsLines.length} lines`;
        }

        if (filtered.length === 0) {
            termBody.innerHTML = `<div style="color:var(--text-muted); font-style:italic; padding:1rem;">${query ? 'No log lines matched "' + escapeHtml(query) + '"' : 'No logs recorded yet'}</div>`;
            return;
        }

        let formatted = '';
        for (let i = 0; i < filtered.length; i++) {
            const line = filtered[i];
            const lower = line.toLowerCase();
            let cls = '';
            if (lower.includes('error') || lower.includes('fail') || lower.includes('fatal') || lower.includes('panic') || lower.includes('403 forbidden') || lower.includes('500')) {
                cls = 'err';
            } else if (lower.includes('warning') || lower.includes('warn') || lower.includes('retry')) {
                cls = 'warn';
            } else if (lower.includes('success') || lower.includes('ready') || lower.includes('listening') || lower.includes('online') || lower.includes('connected')) {
                cls = 'ok';
            } else if (lower.includes('[iptv-proxy]') || lower.includes('info') || lower.includes('action')) {
                cls = 'info';
            }

            formatted += `<div class="log-line ${cls}">${escapeHtml(line)}</div>`;
        }

        termBody.innerHTML = formatted;

        if (autoScroll && autoScroll.checked) {
            termBody.scrollTop = termBody.scrollHeight;
        }
    }

    function toggleLogsWrap(wrap) {
        const termBody = document.getElementById('terminalBody');
        if (termBody) {
            termBody.classList.toggle('no-wrap', !wrap);
        }
    }

    function toggleLogsAutoRefresh() {
        const btn = document.getElementById('logsAutoRefreshState');
        if (logsAutoRefreshTimer) {
            clearInterval(logsAutoRefreshTimer);
            logsAutoRefreshTimer = null;
            if (btn) {
                btn.textContent = 'PAUSED';
                btn.style.color = 'var(--text-secondary)';
            }
        } else {
            startLogsAutoRefresh();
        }
    }

    function startLogsAutoRefresh() {
        if (logsAutoRefreshTimer) clearInterval(logsAutoRefreshTimer);
        const btn = document.getElementById('logsAutoRefreshState');
        if (btn) {
            btn.textContent = 'ON (3s)';
            btn.style.color = 'var(--color-primary)';
        }
        logsAutoRefreshTimer = setInterval(() => {
            if (state.currentTab === 'logs') {
                fetchLogs();
            }
        }, 3000);
    }

    function stopLogsAutoRefresh() {
        if (logsAutoRefreshTimer) {
            clearInterval(logsAutoRefreshTimer);
            logsAutoRefreshTimer = null;
            const btn = document.getElementById('logsAutoRefreshState');
            if (btn) {
                btn.textContent = 'PAUSED';
                btn.style.color = 'var(--text-secondary)';
            }
        }
    }

    function copyLogs(btn) {
        const textToCopy = logsRawText || logsLines.join('\n');
        if (!textToCopy) {
            showToast('No logs to copy', 'error');
            return;
        }
        copyTextToClipboard(textToCopy, btn);
    }

    function clearLogsView() {
        const termBody = document.getElementById('terminalBody');
        if (termBody) {
            termBody.innerHTML = '<div style="color:var(--text-muted); font-style:italic; padding:1rem;">Terminal view cleared. Click Refresh to reload.</div>';
        }
    }

    async function reloadAll() {
        state.renderedTabs = { live: false, vod: false, series: false };
        await Promise.allSettled([
            loadProviders(),
            loadCategories(true),
            loadUsers(),
            loadStreams(),
            loadVpnProxy()
        ]);
        checkVersionStatus();
        if (state.currentTab === 'logs') {
            await fetchLogs();
        }
    }

    // =========================================================
    // 11. STREAM INSPECTOR & WEB PLAYER
    // =========================================================
    const StreamInspector = (() => {
        let tsPlayer = null;
        let hlsPlayer = null;
        let statsTimer = null;

        const el = (id) => document.getElementById(id);
        let currentDisplayUrl = '';

        function resetUI(title, protocol) {
            el('inspModalTitle').innerHTML = `${icon('tv', 18, 'icon-accent')} <span>${escapeHtml(title || 'Stream Inspector')}</span>`;
            el('inspProto').textContent = protocol;
            el('inspVCodec').textContent = 'Probing MSE buffer...';
            el('inspACodec').textContent = 'Probing audio...';
            el('inspRes').textContent = '-';
            el('inspBitrate').textContent = '0.00 Mbps';
            el('inspHealth').textContent = '0.0s / 0 frames';
            el('inspWarning').style.display = 'none';
            setStatus('BUFFERING', 'info');
        }

        function setStatus(text, variant = 'online') {
            const s = el('inspStatusBadge');
            if (s) {
                s.textContent = text;
                s.className = 'url-pill ' + variant;
            }
        }

        function checkAudioWarning(audioCodec) {
            if (!audioCodec) return;
            const lower = audioCodec.toLowerCase();
            if (lower.includes('ac-3') || lower.includes('ac3') || lower.includes('eac3') || lower.includes('mp2')) {
                const warn = el('inspWarning');
                if (warn) {
                    warn.style.display = 'block';
                    warn.innerHTML = `<strong>Audio Notice:</strong> Stream uses <code>${escapeHtml(audioCodec)}</code> broadcast audio. Browser MSE software decoding may mute audio without hardware Dolby pass-through.`;
                }
            }
        }

        function promptUrl() {
            const modal = el('streamInspectorModal');
            if (modal) {
                modal.style.display = 'flex';
                el('inspCustomUrl').focus();
            }
        }

        function inspectRelay(key) {
            const cleanKey = key.startsWith('/') ? key.slice(1) : key;
            const inspectApiUrl = `${window.location.origin}/admin/api/inspect?url=${encodeURIComponent(key)}`;
            const displayUrl = `${window.location.origin}/${cleanKey}`;
            open(displayUrl, `Relay: ${key}`, inspectApiUrl);
        }

        function inspectDirect(uri, username, chanName) {
            let streamType = 'live';
            let streamId = uri;

            const cleanUri = uri.startsWith('/') ? uri.slice(1) : uri;
            const parts = cleanUri.split('/').filter(Boolean);

            if (parts.length >= 2 && (parts[0] === 'live' || parts[0] === 'movie' || parts[0] === 'series')) {
                streamType = parts[0];
                streamId = parts[parts.length - 1];
            } else if (parts.length === 1) {
                streamId = parts[0];
            }

            let ext = '';
            const dotIdx = streamId.lastIndexOf('.');
            if (dotIdx !== -1) {
                ext = streamId.substring(dotIdx);
            } else {
                ext = (streamType === 'live') ? '.ts' : '.mp4';
            }
            const rawID = dotIdx !== -1 ? streamId.substring(0, dotIdx) : streamId;

            const matchedUser = (state.users || []).find(u => u.username === username);
            const userPass = matchedUser ? matchedUser.password : '***';

            let displayUrl = uri;
            if (!displayUrl.startsWith('http://') && !displayUrl.startsWith('https://')) {
                displayUrl = `${window.location.origin}/${streamType}/${encodeURIComponent(username || 'admin')}/${encodeURIComponent(userPass)}/${encodeURIComponent(rawID)}${ext}`;
            }

            const inspectApiUrl = `${window.location.origin}/admin/api/inspect?stream_id=${encodeURIComponent(streamId)}&stream_type=${encodeURIComponent(streamType)}&url=${encodeURIComponent(uri)}`;
            const title = chanName ? `${chanName} (${username})` : `Session: ${username || 'Direct'}`;
            open(displayUrl, title, inspectApiUrl);
        }

        function open(streamUrl, title, inspectApiUrl) {
            if (!streamUrl) return;
            close(false);
            currentDisplayUrl = streamUrl;
            const modal = el('streamInspectorModal');
            if (modal) modal.style.display = 'flex';
            el('inspCustomUrl').value = streamUrl;

            const playbackUrl = inspectApiUrl || streamUrl;
            const video = el('inspVideo');

            const checkUrl = (playbackUrl + ' ' + streamUrl).toLowerCase();
            const isHLS = checkUrl.includes('.m3u8');
            const isVOD = streamUrl.includes('/movie/') || streamUrl.includes('/series/') ||
                          checkUrl.includes('.mp4') || checkUrl.includes('.mkv') ||
                          checkUrl.includes('.avi') || checkUrl.includes('.webm');

            let protocolLabel = 'HTTP MPEG-TS (Zero-Slot Tap)';
            if (isHLS) {
                protocolLabel = 'HLS (M3U8 Manifest)';
            } else if (isVOD) {
                protocolLabel = 'VOD Media (MP4 / MKV Container)';
            } else if (!inspectApiUrl) {
                protocolLabel = 'HTTP MPEG-TS (Direct)';
            }

            resetUI(title, protocolLabel);

            if (isHLS && window.Hls && Hls.isSupported()) {
                hlsPlayer = new Hls({
                    enableWorker: true,
                    lowLatencyMode: false,
                    maxBufferLength: 15,
                    maxMaxBufferLength: 30,
                    backBufferLength: 15
                });
                hlsPlayer.loadSource(playbackUrl);
                hlsPlayer.attachMedia(video);

                hlsPlayer.on(Hls.Events.MANIFEST_PARSED, (_, data) => {
                    setStatus('PLAYING (HLS)', 'online');
                    const level = (data.levels && data.levels[0]) ? data.levels[0] : {};
                    el('inspVCodec').textContent = level.videoCodec || 'H.264 (AVC)';
                    el('inspACodec').textContent = level.audioCodec || 'AAC';
                    checkAudioWarning(level.audioCodec);
                    video.play().catch(() => {});
                });

                hlsPlayer.on(Hls.Events.FRAG_LOADED, (_, data) => {
                    const stats = data.frag.stats;
                    const durationSec = (stats.loading.end - stats.loading.start) / 1000;
                    if (durationSec > 0 && stats.total > 0) {
                        const mbps = ((stats.total * 8) / durationSec / 1e6).toFixed(2);
                        el('inspBitrate').textContent = `${mbps} Mbps`;
                    }
                });

                hlsPlayer.on(Hls.Events.ERROR, (_, data) => {
                    if (data.fatal) {
                        setStatus(`ERROR: ${data.details}`, 'offline');
                    }
                });
            } else if (!isVOD && window.mpegts && mpegts.isSupported()) {
                try {
                    tsPlayer = mpegts.createPlayer({
                        type: 'mse',
                        isLive: true,
                        url: playbackUrl
                    }, {
                        enableWorker: true,
                        enableStashBuffer: true,
                        stashInitialSize: 512,
                        liveBufferLatencyChasing: false,
                        autoCleanupSourceBuffer: true,
                        autoCleanupMaxBackwardDuration: 20,
                        autoCleanupMinBackwardDuration: 10
                    });

                    tsPlayer.attachMediaElement(video);
                    tsPlayer.load();
                    tsPlayer.play().catch(() => {});

                    tsPlayer.on(mpegts.Events.MEDIA_INFO, (info) => {
                        setStatus('PLAYING (MPEG-TS)', 'online');
                        el('inspVCodec').textContent = info.videoCodec || 'H.264 / AVC';
                        el('inspACodec').textContent = info.audioCodec || 'AC-3 / AAC';
                        if (info.width && info.height) {
                            el('inspRes').textContent = `${info.width}x${info.height} @ ${Math.round(info.fps || 0)}fps`;
                        }
                        checkAudioWarning(info.audioCodec);
                    });

                    tsPlayer.on(mpegts.Events.STATISTICS_INFO, (stats) => {
                        if (stats.speed) {
                            const mbps = ((stats.speed * 8) / 1024).toFixed(2);
                            el('inspBitrate').textContent = `${mbps} Mbps`;
                        }
                    });

                    tsPlayer.on(mpegts.Events.ERROR, (errType, errDetail) => {
                        if (errDetail === 'FormatUnsupported' || errType === 'DemuxError') {
                            try { tsPlayer.destroy(); } catch(e){}
                            tsPlayer = null;
                            video.src = playbackUrl;
                            video.play().catch(() => {});
                            setStatus('PLAYING (Native Fallback)', 'online');
                            return;
                        }
                        setStatus(`ERR: ${errDetail}`, 'offline');
                    });
                } catch (e) {
                    video.src = playbackUrl;
                    video.play().catch(() => {});
                    setStatus('PLAYING (Native Fallback)', 'online');
                }
            } else {
                video.src = playbackUrl;
                video.play().catch(() => {});
                setStatus('PLAYING (VOD Media)', 'online');
                el('inspVCodec').textContent = isVOD ? 'MP4 / MKV Video' : 'Native Video';
                el('inspACodec').textContent = 'AAC / Multi-channel';

                video.onloadedmetadata = () => {
                    if (video.videoWidth) {
                        el('inspRes').textContent = `${video.videoWidth}x${video.videoHeight}`;
                    }
                };
            }

            statsTimer = setInterval(() => {
                if (video.videoWidth && el('inspRes').textContent === '-') {
                    el('inspRes').textContent = `${video.videoWidth}x${video.videoHeight}`;
                }
                let buf = 0;
                if (video.buffered && video.buffered.length > 0) {
                    buf = Math.max(0, video.buffered.end(video.buffered.length - 1) - video.currentTime);
                }
                const q = video.getVideoPlaybackQuality ? video.getVideoPlaybackQuality() : {};
                el('inspHealth').textContent = `${buf.toFixed(1)}s buffer / ${q.droppedVideoFrames || 0} dropped`;
            }, 1000);
        }

        function close(hideModal = true) {
            if (statsTimer) { clearInterval(statsTimer); statsTimer = null; }
            if (tsPlayer) { try { tsPlayer.destroy(); } catch(e){} tsPlayer = null; }
            if (hlsPlayer) { try { hlsPlayer.destroy(); } catch(e){} hlsPlayer = null; }
            const video = el('inspVideo');
            if (video) {
                video.pause();
                video.removeAttribute('src');
                video.load();
            }
            if (hideModal) {
                currentDisplayUrl = '';
                const modal = el('streamInspectorModal');
                if (modal) modal.style.display = 'none';
            }
        }

        function copyCurrentUrl() {
            let url = currentDisplayUrl || (el('inspCustomUrl') ? el('inspCustomUrl').value : '');
            if (!url) return;
            if (!url.startsWith('http://') && !url.startsWith('https://')) {
                url = `${window.location.origin}${url.startsWith('/') ? '' : '/'}${url}`;
            }
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(url).then(() => {
                    showToast('Stream URL copied to clipboard!', 'success');
                }).catch(() => {
                    prompt('Copy stream URL:', url);
                });
            } else {
                prompt('Copy stream URL:', url);
            }
        }

        function openInVLC() {
            let url = currentDisplayUrl || (el('inspCustomUrl') ? el('inspCustomUrl').value : '');
            if (!url) return;
            if (!url.startsWith('http://') && !url.startsWith('https://')) {
                url = `${window.location.origin}${url.startsWith('/') ? '' : '/'}${url}`;
            }

            const titleEl = el('inspModalTitle');
            let streamTitle = (titleEl ? titleEl.textContent : 'stream').trim() || 'stream';
            const safeName = streamTitle.replace(/[^a-zA-Z0-9_\-\s]/g, '').trim().replace(/\s+/g, '_') || 'stream';

            const m3uContent = `#EXTM3U\n#EXTINF:-1,${streamTitle}\n${url}\n`;
            const blob = new Blob([m3uContent], { type: 'application/x-mpegurl;charset=utf-8' });
            const downloadUrl = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = downloadUrl;
            a.download = `${safeName}.m3u`;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            setTimeout(() => URL.revokeObjectURL(downloadUrl), 5000);

            try {
                const iframe = document.createElement('iframe');
                iframe.style.display = 'none';
                iframe.src = `vlc://${url}`;
                document.body.appendChild(iframe);
                setTimeout(() => {
                    try { document.body.removeChild(iframe); } catch(e){}
                }, 2000);
            } catch(e){}

            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(url).then(() => {
                    showToast(`Downloaded ${safeName}.m3u (opens VLC) & copied URL!`, 'success');
                }).catch(() => {
                    showToast(`Downloaded ${safeName}.m3u (opens VLC)!`, 'success');
                });
            } else {
                showToast(`Downloaded ${safeName}.m3u (opens VLC)!`, 'success');
            }
        }

        function playCustom() {
            const raw = (el('inspCustomUrl').value || '').trim();
            if (!raw) return;
            let inspectApiUrl = '';
            if (raw.startsWith('http://') || raw.startsWith('https://')) {
                inspectApiUrl = `${window.location.origin}/admin/api/inspect?url=${encodeURIComponent(raw)}`;
            } else {
                const clean = raw.startsWith('/') ? raw : '/' + raw;
                inspectApiUrl = `${window.location.origin}/admin/api/inspect?url=${encodeURIComponent(clean)}`;
            }
            open(raw, 'Custom Stream', inspectApiUrl);
        }

        return { open, close, promptUrl, inspectRelay, inspectDirect, playCustom, copyCurrentUrl, openInVLC };
    })();

    // =========================================================
    // 12. EPG SOURCES & VPS CHANNEL MAPPINGS
    // =========================================================
    async function loadEPGSources() {
        try {
            const res = await fetch('/admin/api/epg-sources');
            if (!res.ok) return;
            const data = await res.json();
            state.epgSources = data.sources || [];
            state.epgPresets = data.presets || [];
            state.epgProgress = data.progress || {};
            state.epgIsRefreshing = !!data.is_refreshing;
            renderEPGPresets();
            renderEPGSourcesTable();
            const badge = el('epgRefreshBadge');
            if (badge) {
                badge.style.display = data.is_refreshing ? 'inline-flex' : 'none';
            }
            if (data.is_refreshing) {
                startEPGSourcePoller();
            }
        } catch (e) {
            console.error('Error loading EPG sources:', e);
        }
    }

    function renderEPGPresets() {
        const container = el('epgPresetsList');
        if (!container) return;
        const presets = state.epgPresets || [];
        const configuredUrls = new Set((state.epgSources || []).map(s => s.url));

        container.innerHTML = presets.map(p => {
            const alreadyAdded = configuredUrls.has(p.url);
            return `
                <button type="button" class="btn btn-secondary btn-sm"
                    style="${alreadyAdded ? 'opacity:0.65; border-color:var(--success-border);' : ''}"
                    onclick="addEPGPreset('${escapeJs(p.id)}')"
                    ${alreadyAdded ? 'disabled title="Preset already added"' : ''}>
                    <span>${escapeHtml(p.name)}</span>
                    <span style="font-size:var(--text-xs); color:${alreadyAdded ? 'var(--success)' : 'var(--color-primary-text)'};">${alreadyAdded ? 'Added' : '+ Add'}</span>
                </button>
            `;
        }).join('');
    }

    function renderEPGSourcesTable() {
        const tbody = el('epgSourcesTableBody');
        if (!tbody) return;
        const sources = state.epgSources || [];
        const epgBadge = el('epgBadge');
        if (epgBadge) epgBadge.textContent = String(sources.length);

        if (sources.length === 0) {
            tbody.innerHTML = `<tr><td colspan="7" style="text-align:center; color:var(--text-secondary); padding:16px;">No external EPG sources configured. Click a 1-click preset above or add a custom XMLTV URL.</td></tr>`;
            return;
        }

        const formatShortDate = (raw) => {
            if (!raw || String(raw).startsWith('0001')) return '-';
            const d = new Date(raw);
            if (isNaN(d.getTime())) return String(raw);
            const mm = String(d.getMonth() + 1).padStart(2, '0');
            const dd = String(d.getDate()).padStart(2, '0');
            const hh = String(d.getHours()).padStart(2, '0');
            const min = String(d.getMinutes()).padStart(2, '0');
            return `${mm}/${dd} ${hh}:${min}`;
        };

        const renderRow = (s, rowClass = '') => {
            const prog = (state.epgProgress || {})[s.id];
            const pillStyle = 'width:98px; padding:4px 6px; font-size:11.5px; justify-content:center; text-align:center; box-sizing:border-box; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; font-variant-numeric:tabular-nums;';
            let countInfo = '';
            const usedCh = s.used_channels || 0;
            const totalCh = s.channel_count || 0;
            const usedLabel = `${usedCh} / ${totalCh}`;
            const dupTip = s.redundant_with
                ? ` · ${s.overlap_pct || 100}% covered by "${s.redundant_with}" (safe to remove)`
                : (usedCh === 0 && totalCh > 0 ? ' · Unused by your active Live TV channels (safe to remove)' : '');

            if (state.epgIsRefreshing && prog && (prog.stage === 'parsing' || prog.stage === 'downloading' || prog.stage === 'queued')) {
                if (prog.stage === 'parsing') {
                    const pct = prog.total_bytes > 0 ? Math.min(100, Math.round((prog.bytes_read || 0) * 100 / prog.total_bytes)) : 0;
                    const pctLabel = prog.total_bytes > 0 ? ` · ${pct}%` : '';
                    countInfo = `
                        <div style="display:flex; flex-direction:column; gap:4px; width:98px;">
                            <span class="url-pill online" style="${pillStyle}" title="${prog.channels || 0} channels · ${prog.programs || 0} programs">${prog.channels || 0} ch${pctLabel}</span>
                            <div style="width:98px; height:4px; border-radius:99px; background:var(--bg-inset); overflow:hidden;">
                                <div style="height:100%; width:${prog.total_bytes > 0 ? pct : 35}%; background:var(--color-primary); transition:width 0.3s ease;"></div>
                            </div>
                        </div>`;
                } else if (prog.stage === 'downloading') {
                    countInfo = `
                        <div style="display:flex; flex-direction:column; gap:4px; width:98px;">
                            <span class="url-pill" style="${pillStyle}">Downloading…</span>
                            <div style="width:98px; height:4px; border-radius:99px; background:var(--bg-inset); overflow:hidden;">
                                <div style="height:100%; width:30%; background:var(--color-primary); opacity:0.65;"></div>
                            </div>
                        </div>`;
                } else {
                    countInfo = `<span class="url-pill" style="${pillStyle}">Queued…</span>`;
                }
            } else if (prog && (prog.stage === 'skipped' || prog.skipped) && (totalCh > 0 || prog.channels > 0)) {
                const chTotal = totalCh || prog.channels || 0;
                const prCount = s.program_count || prog.programs || 0;
                const pillTone = (usedCh === 0 || s.redundant_with) ? 'warning' : 'online';
                countInfo = `<span class="url-pill ${pillTone}" style="${pillStyle}" title="${usedCh} used of ${chTotal} channels · ${prCount} programs · Cached${escapeHtml(dupTip)}">${usedCh} / ${chTotal}</span>`;
            } else if (totalCh > 0 || s.program_count > 0) {
                const pillTone = state.epgIsRefreshing ? 'online' : ((usedCh === 0 || s.redundant_with) ? 'warning' : 'online');
                const extraTag = state.epgIsRefreshing ? '' : (s.redundant_with ? ' · Dup' : (usedCh === 0 ? ' · Unused' : ''));
                countInfo = `<span class="url-pill ${pillTone}" style="${pillStyle}" title="${usedCh} used of ${totalCh} channels · ${s.program_count} programs${escapeHtml(dupTip)}">${usedLabel}${extraTag}</span>`;
            } else if (s.last_error) {
                countInfo = `<span class="url-pill offline" style="${pillStyle}" title="${escapeHtml(s.last_error)}">Error</span>`;
            } else if (!s.enabled) {
                countInfo = `<span class="url-pill" style="${pillStyle} opacity:0.6;">Disabled</span>`;
            } else if (s.last_updated && !s.last_updated.startsWith('0001')) {
                countInfo = `<span class="url-pill" style="${pillStyle} opacity:0.75;">0 / 0</span>`;
            } else {
                countInfo = `<span class="url-pill" style="${pillStyle} opacity:0.75;">Pending</span>`;
            }

            const lastUp = formatShortDate(s.last_updated);
            const webUp = formatShortDate(s.web_last_modified);
            let isNewerOnline = false;
            if (s.web_last_modified && s.last_updated && !s.last_updated.startsWith('0001')) {
                const webTime = Date.parse(s.web_last_modified);
                const vpsTime = Date.parse(s.last_updated);
                if (!isNaN(webTime) && !isNaN(vpsTime) && webTime > vpsTime + 60000) {
                    isNewerOnline = true;
                }
            }
            const webCell = isNewerOnline
                ? `<span style="color:var(--warning); font-weight:600;" title="Newer version available online — click Refresh on this row">${escapeHtml(webUp)}</span>`
                : `<span style="color:var(--text-secondary);">${escapeHtml(webUp)}</span>`;
            const refreshBtnClass = isNewerOnline ? 'btn btn-test btn-sm' : 'btn btn-secondary btn-sm';
            const refreshBtnTitle = isNewerOnline
                ? 'Online XML is newer than VPS cache — click to refresh this source only'
                : 'Refresh this XMLTV source only';

            const safeIdJs = escapeJs(s.id);
            const safeIdHtml = escapeHtml(s.id);

            return `
                <tr class="${rowClass}">
                    <td>
                        <input type="checkbox" class="epg-source-cb" ${s.enabled ? 'checked' : ''} onchange="toggleEPGSource('${safeIdJs}', this.checked)">
                    </td>
                    <td><strong style="color:var(--text-primary);" title="${escapeHtml(s.name)}">${escapeHtml(s.name.replace(/\s*\([^)]*\)\s*$/, ''))}</strong></td>
                    <td><code title="${escapeHtml(s.url)}">${escapeHtml(s.url)}</code></td>
                    <td>${countInfo}</td>
                    <td>${webCell}</td>
                    <td><span style="color:var(--text-secondary);">${escapeHtml(lastUp)}</span></td>
                    <td style="text-align:center; white-space:nowrap;">
                        <div class="table-action-group" style="gap:6px; justify-content:center;">
                            <button type="button" class="btn btn-secondary btn-sm" onclick="toggleEPGSourceInlineEdit('${safeIdJs}')" title="Edit Source Name & XMLTV URL" aria-label="Edit ${escapeHtml(s.name)}">${icon('pencil', 14)}</button>
                            <button type="button" class="${refreshBtnClass}" onclick="refreshEPGSource('${safeIdJs}', this)" title="${refreshBtnTitle}" aria-label="Refresh ${escapeHtml(s.name)}">${icon('refresh-cw', 14)}</button>
                            <button type="button" class="btn btn-danger btn-sm" onclick="deleteEPGSource('${safeIdJs}')" title="Delete EPG Source" aria-label="Delete ${escapeHtml(s.name)}">${icon('trash-2', 14)}</button>
                        </div>
                    </td>
                </tr>
                <tr id="epgSourceInlineEditRow_${safeIdHtml}" class="inline-edit-row" style="display:none;">
                    <td colspan="7">
                        <div class="inline-edit-card">
                            <div class="section-header" style="margin-bottom:var(--space-3);">
                                <div></div>
                                <button type="button" class="modal-close" onclick="toggleEPGSourceInlineEdit('${safeIdJs}', false)" title="Close">${icon('x', 15)}</button>
                            </div>
                            <form onsubmit="event.preventDefault(); saveEPGSourceInline('${safeIdJs}');">
                                <div class="form-grid-auto">
                                    <div class="form-group">
                                        <label for="epgEditName_${safeIdHtml}">Source Name</label>
                                        <input type="text" id="epgEditName_${safeIdHtml}" value="${escapeHtml(s.name)}" required>
                                    </div>
                                    <div class="form-group">
                                        <label for="epgEditUrl_${safeIdHtml}">XMLTV URL</label>
                                        <input type="url" id="epgEditUrl_${safeIdHtml}" value="${escapeHtml(s.url)}" required>
                                    </div>
                                </div>
                                <div class="form-actions" style="margin-top:var(--space-3);">
                                    <button type="button" class="btn btn-secondary btn-sm" onclick="toggleEPGSourceInlineEdit('${safeIdJs}', false)">Cancel</button>
                                    <button type="submit" class="btn btn-sm">${icon('save', 14)} <span>Save Changes</span></button>
                                </div>
                            </form>
                        </div>
                    </td>
                </tr>
            `;
        };

        if (state.epgIsRefreshing) {
            tbody.innerHTML = sources.map(s => {
                const prog = (state.epgProgress || {})[s.id];
                let rowClass = '';
                if (prog && (prog.stage === 'downloading' || prog.stage === 'parsing')) {
                    rowClass = 'epg-row-active';
                } else if (prog && prog.stage === 'queued') {
                    rowClass = 'epg-row-queued';
                }
                return renderRow(s, rowClass);
            }).join('');
            return;
        }

        tbody.innerHTML = sources.map(s => renderRow(s)).join('');
    }

    function toggleEPGSourceInlineEdit(id, force) {
        const row = document.getElementById(`epgSourceInlineEditRow_${id}`);
        if (!row) return;
        const isHidden = row.style.display === 'none' || row.style.display === '';
        const show = force !== undefined ? force : isHidden;
        document.querySelectorAll('[id^="epgSourceInlineEditRow_"]').forEach(r => { r.style.display = 'none'; });
        row.style.display = show ? 'table-row' : 'none';
    }

    async function saveEPGSourceInline(id) {
        const nameEl = document.getElementById(`epgEditName_${id}`);
        const urlEl = document.getElementById(`epgEditUrl_${id}`);
        if (!nameEl || !urlEl) return;
        const name = (nameEl.value || '').trim();
        const url = (urlEl.value || '').trim();
        if (!name || !url) {
            showToast('Source Name and XMLTV URL are required', 'warning');
            return;
        }
        const updatedSources = (state.epgSources || []).map(s =>
            s.id === id ? { ...s, name, url } : s
        );
        try {
            const res = await fetch('/admin/api/epg-sources', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ sources: updatedSources })
            });
            const data = await res.json();
            if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);
            state.epgSources = data.sources || updatedSources;
            renderEPGSourcesTable();
            showToast('EPG source updated', 'success');
        } catch (e) {
            showToast('Error updating EPG source: ' + e.message, 'error');
        }
    }

    async function addEPGPreset(presetId) {
        const preset = (state.epgPresets || []).find(p => p.id === presetId);
        if (!preset) return;
        try {
            const res = await fetch('/admin/api/epg-sources', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name: preset.name, url: preset.url })
            });
            if (res.ok) await loadEPGSources();
        } catch (e) {
            console.error('Error adding EPG preset:', e);
        }
    }

    async function addCustomEPGSource(e) {
        e.preventDefault();
        const nameInput = el('newEpgName');
        const urlInput = el('newEpgUrl');
        const name = nameInput.value.trim();
        const url = urlInput.value.trim();
        if (!url) return;

        try {
            const res = await fetch('/admin/api/epg-sources', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name: name || 'Custom EPG', url: url })
            });
            if (res.ok) {
                nameInput.value = '';
                urlInput.value = '';
                await loadEPGSources();
            }
        } catch (err) {
            console.error('Error adding custom EPG source:', err);
        }
    }

    async function toggleEPGSource(id, enabled) {
        const sources = (state.epgSources || []).map(s => (s.id === id ? { ...s, enabled: enabled } : s));
        try {
            await fetch('/admin/api/epg-sources', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ sources: sources })
            });
            await loadEPGSources();
        } catch (e) {
            console.error('Error toggling EPG source:', e);
        }
    }

    async function deleteEPGSource(id) {
        if (!confirm('Are you sure you want to remove this EPG source?')) return;
        try {
            const res = await fetch(`/admin/api/epg-sources/${encodeURIComponent(id)}`, { method: 'DELETE' });
            if (res.ok) await loadEPGSources();
        } catch (e) {
            console.error('Error deleting EPG source:', e);
        }
    }

    let epgSourcePollerTimer = null;
    let epgSourcePollInFlight = false;

    function startEPGSourcePoller(onDone) {
        if (epgSourcePollerTimer) return;
        let attempts = 0;
        epgSourcePollerTimer = setInterval(async () => {
            if (epgSourcePollInFlight) return;
            epgSourcePollInFlight = true;
            attempts++;
            try {
                const res = await fetch('/admin/api/epg-sources');
                if (!res.ok) throw new Error('poll failed');
                const data = await res.json();
                state.epgSources = data.sources || [];
                state.epgProgress = data.progress || {};
                state.epgIsRefreshing = !!data.is_refreshing;
                renderEPGSourcesTable();
                const badge = el('epgRefreshBadge');
                if (badge) badge.style.display = state.epgIsRefreshing ? 'inline-flex' : 'none';
                if (!state.epgIsRefreshing || attempts >= 180) {
                    clearInterval(epgSourcePollerTimer);
                    epgSourcePollerTimer = null;
                    if (badge) badge.style.display = 'none';
                    if (!state.epgIsRefreshing) {
                        const progs = Object.values(state.epgProgress || {});
                        const skipped = progs.filter(p => p && (p.stage === 'skipped' || p.skipped)).length;
                        const updated = progs.filter(p => p && p.stage === 'done' && !p.skipped).length;
                        if (skipped > 0 && updated === 0) {
                            showToast(`EPG up to date: ${skipped} source${skipped > 1 ? 's' : ''} matched cache (skipped download)`, 'info');
                        } else if (skipped > 0 && updated > 0) {
                            showToast(`EPG refresh done: ${updated} updated, ${skipped} unchanged (cached)`, 'success');
                        } else if (updated > 0) {
                            showToast(`EPG refresh done: ${updated} source${updated > 1 ? 's' : ''} updated`, 'success');
                        }
                        state.epgGuideSchedules = {};
                        loadEPGMatchReview().catch(() => {});
                    }
                    if (typeof onDone === 'function') onDone();
                }
            } catch (_) {
                if (attempts >= 180) {
                    clearInterval(epgSourcePollerTimer);
                    epgSourcePollerTimer = null;
                    if (typeof onDone === 'function') onDone();
                }
            } finally {
                epgSourcePollInFlight = false;
            }
        }, 2000);
    }

    async function refreshEPGSource(id, button) {
        if (button) { button.disabled = true; button.title = 'Refreshing this XMLTV source…'; }
        try {
            const response = await fetch(`/admin/api/epg-sources/${encodeURIComponent(id)}/refresh`, { method: 'POST' });
            if (!response.ok) {
                const errData = await response.json().catch(() => ({}));
                throw new Error(errData.error || `Refresh failed (${response.status})`);
            }
            const badge = el('epgRefreshBadge');
            if (badge) { badge.textContent = 'Updating source…'; badge.style.display = 'inline-flex'; }
            state.epgIsRefreshing = true;
            startEPGSourcePoller(() => {
                if (button) { button.disabled = false; button.title = 'Refresh this XMLTV source only'; }
            });
        } catch (error) {
            console.error('Error refreshing XMLTV source:', error);
            showToast(error.message || 'Error refreshing XMLTV source', 'warning');
            if (button) { button.disabled = false; button.title = 'Refresh this XMLTV source only'; }
        }
    }

    async function refreshEPGSources() {
        const btn = el('btnRefreshEPG');
        const badge = el('epgRefreshBadge');
        if (btn) btn.disabled = true;
        if (badge) {
            badge.textContent = 'Updating...';
            badge.style.display = 'inline-flex';
        }
        try {
            const response = await fetch('/admin/api/epg-sources/refresh?force=true', { method: 'POST' });
            if (!response.ok) {
                const errData = await response.json().catch(() => ({}));
                throw new Error(errData.error || `Refresh failed (${response.status})`);
            }
            state.epgIsRefreshing = true;
            startEPGSourcePoller(() => {
                if (btn) btn.disabled = false;
            });
        } catch (e) {
            console.error('Error refreshing EPG sources:', e);
            showToast(e.message || 'Error refreshing EPG sources', 'warning');
            if (btn) btn.disabled = false;
            if (badge) badge.style.display = 'none';
        }
    }

    function getEPGCompareStreamID(stream) {
        return String(stream.stream_id || stream.streamId || stream.id || '');
    }

    function getEPGCompareCategory(stream) {
        const categoryID = String(stream.category_id || stream.categoryId || '');
        const category = (state.live || []).find(item => String(item.id) === categoryID);
        const supplied = category ? String(category.name || '') : String(stream.category_name || stream.category || '');
        if (supplied) return supplied;
        const name = String(stream.name || '');
        const regionMatch = name.match(/^\s*(CAFR|CA|US|FR|UK)(?:[-_\s])/i);
        if (!regionMatch) return '';
        const code = regionMatch[1].toUpperCase();
        const labels = { CA: 'CA · Canada (from channel label)', CAFR: 'CA/FR · Canada & France (from channel label)', US: 'US · United States (from channel label)', FR: 'FR · France (from channel label)', UK: 'UK · United Kingdom (from channel label)' };
        return labels[code] || code;
    }

    function getEPGGuideCategoryName(stream) {
        const id = String(stream.category_id || stream.categoryId || '');
        const category = (state.live || []).find(item => String(item.category_id ?? item.id) === id);
        return category ? String(category.category_name || category.name || '') : String(stream.category_name || stream.category || '');
    }

    function getEPGGuideCountryCode(value) {
        const token = String(value || '').trim().toUpperCase().replace(/[0-9]+$/g, '').trim();
        const aliases = {
            CH: ['CH', 'CHE', 'SWISS', 'SWITZERLAND', 'SCHWEIZ', 'SUISSE'], ESP: ['ESP', 'ES', 'ESPAÑA', 'ESPANA', 'SPAIN'],
            UK: ['UK', 'GB', 'GBR', 'ENGLAND', 'UNITED KINGDOM', 'BRITAIN'], USA: ['US', 'USA', 'UNITED STATES', 'UNITED STATES OF AMERICA'],
            CA: ['CA', 'CAN', 'CANADA'], FR: ['FR', 'FRA', 'FRANCE'], DE: ['DE', 'GER', 'GERMANY', 'DEUTSCHLAND'],
            IT: ['IT', 'ITA', 'ITALY', 'ITALIA'], PT: ['PT', 'POR', 'PORTUGAL'], MX: ['MX', 'MEX', 'MEXICO', 'MÉXICO'],
            AU: ['AU', 'AUS', 'AUSTRALIA'], NL: ['NL', 'NLD', 'NETHERLANDS', 'HOLLAND'], BE: ['BE', 'BEL', 'BELGIUM', 'BELGIQUE'],
            IE: ['IE', 'IRL', 'IRELAND'], BR: ['BR', 'BRA', 'BRAZIL', 'BRASIL'], GR: ['GR', 'GRC', 'GREECE'], CY: ['CY', 'CYP', 'CYPRUS'],
            MT: ['MT', 'MLT', 'MALTA'], PL: ['PL', 'POL', 'POLAND'], RO: ['RO', 'ROU', 'ROMANIA'], DK: ['DK', 'DNK', 'DENMARK'],
            NO: ['NO', 'NOR', 'NORWAY'], SE: ['SE', 'SWE', 'SWEDEN'], FI: ['FI', 'FIN', 'FINLAND'], IS: ['IS', 'ISL', 'ICELAND'],
            AL: ['AL', 'ALB', 'ALBANIA'], HR: ['HR', 'HRV', 'CROATIA', 'HRVATSKA'], RS: ['RS', 'SRB', 'SERBIA', 'SRBIJA'],
            MK: ['MK', 'MKD', 'MACEDONIA'], ME: ['ME', 'MNE', 'MONTENEGRO'], SI: ['SI', 'SVN', 'SLOVENIA', 'SLOVENIJA'],
            BG: ['BG', 'BGR', 'BULGARIA'], HU: ['HU', 'HUN', 'HUNGARY'], AZ: ['AZ', 'AZE', 'AZERBAIJAN'], EE: ['EE', 'EST', 'ESTONIA'],
            LV: ['LV', 'LVA', 'LATVIA'], SK: ['SK', 'SVK', 'SLOVAKIA'], CZ: ['CZ', 'CZE', 'CZECH REPUBLIC'], RU: ['RU', 'RUS', 'RUSSIA'],
            UA: ['UA', 'UKR', 'UKRAINE'], LT: ['LT', 'LTU', 'LITHUANIA'], GE: ['GE', 'GEO', 'GEORGIA'], TR: ['TR', 'TUR', 'TURKEY', 'TURKISH'],
            IN: ['IN', 'IND', 'INDIA'], PK: ['PK', 'PAK', 'PAKISTAN'], MY: ['MY', 'MYS', 'MALAYSIA'], VN: ['VN', 'VNM', 'VIETNAM'],
            ID: ['ID', 'IDN', 'INDONESIA'], SG: ['SG', 'SGP', 'SINGAPORE'], TH: ['TH', 'THA', 'THAILAND'], PH: ['PH', 'PHL', 'PHILIPPINES'],
            NZ: ['NZ', 'NZL', 'NEW ZEALAND'], ZA: ['ZA', 'ZAF', 'SOUTH AFRICA'], NG: ['NG', 'NGA', 'NIGERIA'], SN: ['SN', 'SEN', 'SENEGAL'],
            MA: ['MA', 'MAR', 'MOROCCO'], DZ: ['DZ', 'DZA', 'ALGERIA'], TN: ['TN', 'TUN', 'TUNISIA'], EG: ['EG', 'EGY', 'EGYPT'],
            AE: ['AE', 'UAE', 'UNITED ARAB EMIRATES'], SA: ['SA', 'SAU', 'SAUDI', 'SAUDI ARABIA'], QA: ['QA', 'QAT', 'QATAR'],
            AR: ['ARG', 'ARGENTINA'], BO: ['BOL', 'BOLIVIA'], CL: ['CL', 'CHL', 'CHILE'], CO: ['CO', 'COL', 'COLOMBIA'],
            PE: ['PE', 'PER', 'PERU'], UY: ['UY', 'URY', 'URUGUAY'], EC: ['EC', 'ECU', 'ECUADOR']
        };
        for (const [code, values] of Object.entries(aliases)) if (values.includes(token)) return code;
        return '';
    }

    function cleanMusicDisplayTitle(name) {
        let cleaned = String(name || '').trim();
        while (true) {
            const next = cleaned.replace(/^[A-Za-z]{1,12}\s*[-–—]\s*/, '').trim();
            if (!next || next === cleaned) break;
            cleaned = next;
        }
        return cleaned;
    }

    function getEPGGuideCountry(categoryName, channelName = '') {
        const catUpper = String(categoryName || '').trim().toUpperCase();
        if (catUpper === 'MUSIC' || catUpper.startsWith('MUSIC |')) return 'MUSIC';
        for (const source of [categoryName, channelName]) {
            const tokens = String(source || '').replace(/^\[[^\]]+\]\s*/, '').split(/[|:/–—-]+/).map(token => token.trim()).filter(Boolean);
            for (const token of tokens) {
                const country = getEPGGuideCountryCode(token);
                if (country) return country;
            }
        }
        return 'Other';
    }

    function getEPGGuideSectionLabel(name) {
        const parts = String(name || '').split('|').map(part => part.trim()).filter(Boolean);
        while (parts.length > 1 && ['EU', 'AM', 'AR', 'AS', 'AF', 'VIP'].includes(parts[0].toUpperCase())) parts.shift();
        if (parts.length > 1 && getEPGGuideCountryCode(parts[0])) parts.shift();
        if (parts.length > 1 && parts[0].toUpperCase() === 'MUSIC') parts.shift();
        return parts.join(' | ') || String(name || 'Other');
    }

    function getEPGGuideCategories() {
        return (state.live || []).map((category, index) => ({
            id: String(category.category_id ?? category.id ?? ''),
            name: String(category.category_name || category.name || ''),
            enabled: (() => {
                const checkbox = el(`live-${index}`);
                return checkbox ? checkbox.checked : isSelected('live', String(category.category_name || category.name || ''));
            })()
        })).filter(category => category.id && category.name && category.enabled);
    }

    function renderEPGProviderTVGuide() {
        const countryList = el('epgGuideCountries');
        const rows = el('epgGuideChannelRows');
        if (!countryList || !rows) return;
        if (!(state.epgLiveStreams || []).length) {
            rows.innerHTML = '<div class="epg-tv-empty">Loading selected Playlist Group channels…</div>';
            return;
        }
        const categories = getEPGGuideCategories();
        if (!state.epgGuideSelectionRestored) {
            let hasSavedSelection = false;
            try {
                const savedValue = localStorage.getItem('epgGuideSelection');
                if (savedValue) {
                    const saved = JSON.parse(savedValue);
                    hasSavedSelection = true;
                    if (saved.country) state.epgGuideSelectedCountry = saved.country;
                    if (saved.category) state.epgGuideSelectedCategory = saved.category;
                    state.epgGuideExpandedCountry = saved.expandedCountry || '';
                }
            } catch (_) {}
            state.epgGuideSelectionRestored = hasSavedSelection;
        }
        const enabledCategoryIDs = new Set(categories.map(category => category.id));
        const enabledStreams = (state.epgLiveStreams || []).filter(stream => enabledCategoryIDs.has(String(stream.category_id || stream.categoryId || '')));
        const countryByCategory = new Map(categories.map(category => {
            const sample = enabledStreams.find(stream => String(stream.category_id || stream.categoryId || '') === category.id);
            return [category.id, getEPGGuideCountry(category.name, String(sample?.name || ''))];
        }));
        const countryCounts = {};
        for (const stream of enabledStreams) {
            const categoryName = getEPGGuideCategoryName(stream);
            const country = getEPGGuideCountry(categoryName, String(stream.name || ''));
            countryCounts[country] = (countryCounts[country] || 0) + 1;
        }
        const countries = [...new Set(countryByCategory.values())].filter(country => countryCounts[country] > 0).sort((a, b) => a === 'Other' ? 1 : b === 'Other' ? -1 : a.localeCompare(b));
        if (!state.epgGuideSelectedCountry || !countries.includes(state.epgGuideSelectedCountry)) {
            state.epgGuideSelectedCountry = countries.reduce((best, country) => !best || countryCounts[country] > countryCounts[best] ? country : best, '') || 'Other';
        }
        let countryCategories = categories.filter(category => countryByCategory.get(category.id) === state.epgGuideSelectedCountry);
        if (state.epgGuideSelectedCategory !== '*' && (!state.epgGuideSelectedCategory || !countryCategories.some(category => category.id === state.epgGuideSelectedCategory))) {
            state.epgGuideSelectedCategory = countryCategories.reduce((best, category) => {
                const count = enabledStreams.filter(stream => String(stream.category_id || stream.categoryId || '') === category.id).length;
                const bestCount = best ? enabledStreams.filter(stream => String(stream.category_id || stream.categoryId || '') === best.id).length : -1;
                return count > bestCount ? category : best;
            }, null)?.id || countryCategories[0]?.id || '';
        }
        if (!state.epgGuideSelectionRestored) {
            state.epgGuideExpandedCountry = state.epgGuideSelectedCountry;
            state.epgGuideSelectionRestored = true;
        }
        if (state.epgGuideExpandedCountry && !countries.includes(state.epgGuideExpandedCountry)) state.epgGuideExpandedCountry = state.epgGuideSelectedCountry;
        countryList.innerHTML = countries.map(country => {
            const countrySectionCategories = categories.filter(category => countryByCategory.get(category.id) === country);
            const expanded = country === state.epgGuideExpandedCountry;
            const sectionButtons = countrySectionCategories.map(category => {
                const count = enabledStreams.filter(stream => String(stream.category_id || stream.categoryId || '') === category.id).length;
                const selected = country === state.epgGuideSelectedCountry && category.id === state.epgGuideSelectedCategory;
                return `<button type="button" class="epg-tv-nav-button epg-tv-section-button ${selected ? 'selected' : ''}" data-guide-category="${escapeHtml(category.id)}">${escapeHtml(getEPGGuideSectionLabel(category.name))}<small>${count}</small></button>`;
            }).join('');
            return `<div class="epg-tv-country-item"><button type="button" class="epg-tv-nav-button epg-tv-country-button ${country === state.epgGuideSelectedCountry && state.epgGuideSelectedCategory === '*' ? 'selected' : ''}" data-guide-country="${escapeHtml(country)}" aria-expanded="${expanded}">${escapeHtml(country)}<small>${countryCounts[country] || 0}</small></button>${expanded ? `<div class="epg-tv-country-sections">${sectionButtons}</div>` : ''}</div>`;
        }).join('') || '<span class="help-text">No selected Playlist Groups have channels in the guide.</span>';
        countryList.querySelectorAll('[data-guide-country]').forEach(button => button.addEventListener('click', () => {
            const country = button.dataset.guideCountry;
            if (state.epgGuideExpandedCountry === country) {
                state.epgGuideExpandedCountry = '';
            } else {
                state.epgGuideSelectedCountry = country;
                state.epgGuideExpandedCountry = country;
                state.epgGuideSelectedCategory = '*';
            }
            saveEPGGuideSelection();
            renderEPGProviderTVGuide();
        }));
        countryList.querySelectorAll('[data-guide-category]').forEach(button => button.addEventListener('click', () => {
            state.epgGuideSelectedCategory = button.dataset.guideCategory;
            state.epgGuideExpandedCountry = state.epgGuideSelectedCountry;
            saveEPGGuideSelection();
            renderEPGProviderTVGuide();
        }));

        const query = (el('epgGuideSearch')?.value || '').trim().toLowerCase();
        let channels = enabledStreams.filter(stream => {
            const categoryName = getEPGGuideCategoryName(stream);
            const country = getEPGGuideCountry(categoryName, String(stream.name || ''));
            if (query) return `${stream.num || ''} ${stream.name || ''} ${getEPGCompareStreamID(stream)} ${stream.epg_channel_id || ''} ${categoryName} ${country}`.toLowerCase().includes(query);
            return country === state.epgGuideSelectedCountry && (state.epgGuideSelectedCategory === '*' || String(stream.category_id || stream.categoryId || '') === state.epgGuideSelectedCategory);
        });
        const isMusicView = !query && state.epgGuideSelectedCountry === 'MUSIC';
        if (isMusicView) {
            channels.sort((a, b) => cleanMusicDisplayTitle(a.name).localeCompare(cleanMusicDisplayTitle(b.name), undefined, { sensitivity: 'base' }));
        } else {
            channels.sort((a, b) => {
                const numA = Number(a.num || a.stream_id || a.id || 0);
                const numB = Number(b.num || b.stream_id || b.id || 0);
                return numA - numB || String(a.name || '').localeCompare(String(b.name || ''));
            });
        }
        const onlyMissingToggle = el('epgGuideOnlyMissing');
        if (onlyMissingToggle) onlyMissingToggle.checked = epgGuideOnlyMissing;
        if (epgGuideOnlyMissing) {
            const now = Date.now();
            channels = channels.filter(stream => {
                const id = getEPGCompareStreamID(stream);
                return !epgGuideHasData(state.epgGuideSchedules[id]) || (epgGuideRevealUntil[id] || 0) > now;
            });
        }
        el('epgGuideDateTime').textContent = new Date().toLocaleString([], {weekday:'short', month:'short', day:'numeric', hour:'2-digit', minute:'2-digit'});
        renderEPGGuideTimeScale();
        el('epgGuideSectionLabel').textContent = (query ? `Search results · ${channels.length} selected-group channels` : `${state.epgGuideSelectedCountry} · ${state.epgGuideSelectedCategory === '*' ? 'All selected sections' : getEPGGuideSectionLabel(countryCategories.find(category => category.id === state.epgGuideSelectedCategory)?.name || '')}`)
            + (epgGuideOnlyMissing ? ` · ${channels.length} without guide data` : '');
        if (!channels.length) {
            rows.innerHTML = epgGuideOnlyMissing
                ? '<div class="epg-tv-empty">Every channel in this view has guide data.</div>'
                : '<div class="epg-tv-empty">No channels found. Try another country, section, channel number or name.</div>';
            return;
        }
        const visibleChannels = channels;
        rows.innerHTML = visibleChannels.map((stream, index) => {
            const id = getEPGCompareStreamID(stream);
            const schedule = state.epgGuideSchedules[id] || [];
            const selected = state.epgCompareSelectedStream && getEPGCompareStreamID(state.epgCompareSelectedStream) === id;
            const logo = stream.stream_icon || stream.streamIcon || stream.icon || '';
            const timeline = renderEPGGuideTimeline(schedule);
            const updatedAt = state.epgCustomMappingUpdated?.[id];
            const updatedLabel = updatedAt ? new Date(updatedAt).toLocaleDateString() : '';
            const offsetMin = Number(state.epgCustomOffsets?.[id] || state.epgCustomOffsets?.[stream.name] || 0);
            const offsetBadge = offsetMin !== 0 ? `<span class="epg-tv-offset-badge" title="Décalage horaire XMLTV">${offsetMin > 0 ? '+' : ''}${offsetMin}m</span>` : '';
            const offsetControls = selected ? `<div class="epg-tv-offset-controls"><button type="button" class="epg-tv-offset-btn" data-offset-stream="${escapeHtml(id)}" data-offset-delta="30" title="Avancer la grille de 30 minutes (+30m)">+</button><button type="button" class="epg-tv-offset-btn" data-offset-stream="${escapeHtml(id)}" data-offset-delta="-30" title="Reculer la grille de 30 minutes (-30m)">−</button></div>` : '';
            const displayNum = isMusicView ? String(index + 1) : (stream.num || String(index + 1));
            const displayName = isMusicView ? (cleanMusicDisplayTitle(stream.name) || `Channel ${id}`) : (stream.name || `Channel ${id}`);
            const rowClasses = `epg-tv-channel-row ${isMusicView ? 'epg-tv-music-row' : ''} ${selected ? 'selected' : ''} ${epgGuideOnlyMissing && (epgGuideRevealUntil[id] || 0) > Date.now() ? 'epg-tv-row-found' : ''}`;
            const innerHtml = `${isMusicView ? `<button type="button" class="epg-tv-music-delete-btn" data-delete-music-channel="${escapeHtml(id)}" title="Retirer définitivement ce canal de MUSIC">DELETE</button>` : ''}<span class="epg-tv-channel-number">${escapeHtml(displayNum)}</span>${logo ? `<img class="epg-tv-channel-logo" src="${escapeHtml(logo)}" alt="" loading="lazy" referrerpolicy="no-referrer" onerror="this.style.visibility='hidden'">` : '<span class="epg-tv-channel-logo" aria-hidden="true"></span>'}<div class="epg-tv-channel-name-wrap"><strong class="epg-tv-channel-name" title="${escapeHtml(stream.name || '')}">${escapeHtml(displayName)}${offsetBadge}${updatedLabel ? `<small style="display:block;font-size:10px;font-weight:400;color:var(--text-secondary);">ADMIN UPDATED · ${escapeHtml(updatedLabel)}</small>` : ''}</strong>${offsetControls}</div><div class="epg-tv-timeline">${timeline}</div>`;
            return `<div role="button" tabindex="0" class="${rowClasses}" data-guide-stream="${escapeHtml(id)}">${innerHtml}</div>`;
        }).join('');
        rows.querySelectorAll('[data-delete-music-channel]').forEach(delBtn => delBtn.addEventListener('click', (event) => {
            event.stopPropagation();
            deleteMusicChannel(delBtn.dataset.deleteMusicChannel, delBtn);
        }));
        rows.querySelectorAll('[data-offset-stream]').forEach(offsetBtn => offsetBtn.addEventListener('click', (event) => {
            event.stopPropagation();
            adjustEPGGuideOffset(offsetBtn.dataset.offsetStream, Number(offsetBtn.dataset.offsetDelta || 0), offsetBtn);
        }));
        rows.querySelectorAll('[data-guide-stream]').forEach(button => {
            button.addEventListener('click', () => {
                const stream = visibleChannels.find(item => getEPGCompareStreamID(item) === button.dataset.guideStream);
                if (stream) selectEPGGuideChannel(stream);
            });
            if (button.tagName !== 'BUTTON') {
                button.addEventListener('keydown', (event) => {
                    if (event.key === 'Enter' || event.key === ' ') {
                        event.preventDefault();
                        const stream = visibleChannels.find(item => getEPGCompareStreamID(item) === button.dataset.guideStream);
                        if (stream) selectEPGGuideChannel(stream);
                    }
                });
            }
        });
        loadEPGGuideSchedules(visibleChannels);
    }

    async function adjustEPGGuideOffset(streamId, deltaMinutes, button) {
        if (!streamId || !deltaMinutes) return;
        const currentOffset = Number(state.epgCustomOffsets?.[streamId] || 0);
        const nextOffset = currentOffset + deltaMinutes;
        const row = button?.closest('[data-guide-stream]');
        const btns = row ? row.querySelectorAll('[data-offset-stream]') : [];
        btns.forEach(b => { b.disabled = true; });
        try {
            const res = await fetch('/admin/api/epg-offset', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ channel_id: String(streamId), offset_minutes: nextOffset })
            });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
            state.epgCustomOffsets = data.offsets || { ...state.epgCustomOffsets, [streamId]: nextOffset };
            if (nextOffset === 0) delete state.epgCustomOffsets[streamId];
            delete state.epgGuideSchedules[streamId];
            renderEPGProviderTVGuide();
            const selected = state.epgCompareSelectedStream;
            if (selected && getEPGCompareStreamID(selected) === String(streamId)) {
                fetchEPGGuideSchedule(selected).then(schedule => {
                    if (state.epgCompareSelectedStream && getEPGCompareStreamID(state.epgCompareSelectedStream) === String(streamId)) {
                        renderEPGGuideProgramInfo(selected, schedule);
                        renderEPGProviderTVGuideRowsOnly();
                    }
                }).catch(() => {});
            }
            const label = nextOffset === 0 ? '0 min (réinitialisé)' : `${nextOffset > 0 ? '+' : ''}${nextOffset} min`;
            showToast(`Grille ajustée : ${label} (XMLTV mis à jour)`, 'success');
        } catch (err) {
            btns.forEach(b => { b.disabled = false; });
            showToast('Échec du décalage horaire : ' + err.message, 'error');
        }
    }

    async function loadCustomMusicChannels() {
        try {
            const res = await fetch('/admin/api/music-channels/custom');
            if (!res.ok) return;
            const data = await res.json();
            renderCustomMusicChannels(data.channels || []);
        } catch (_) {}
    }

    function renderCustomMusicChannels(channels) {
        const badge = document.getElementById('customMusicCountBadge');
        const listEl = document.getElementById('customMusicChannelsList');
        const clearBtn = document.getElementById('btnClearCustomMusic');
        if (badge) badge.textContent = String(channels.length);
        if (clearBtn) clearBtn.style.display = channels.length > 0 ? '' : 'none';
        if (!listEl) return;

        if (channels.length === 0) {
            listEl.style.display = 'none';
            listEl.innerHTML = '';
            return;
        }
        listEl.style.display = 'block';
        listEl.innerHTML = channels.map(ch => `
            <div style="display:flex;align-items:center;justify-content:space-between;gap:10px;padding:6px 4px;border-bottom:1px solid rgba(255,255,255,.06);font-size:12px;">
                <div style="min-width:0;flex:1;">
                    <strong style="display:block;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;">${escapeHtml(ch.name || ch.id)}</strong>
                    <span style="display:block;color:var(--text-secondary);font-size:11px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;">${escapeHtml(ch.url || '')}</span>
                </div>
                <button type="button" class="epg-tv-music-delete-btn" onclick="deleteMusicChannel('${escapeHtml(ch.id)}', this)">DELETE</button>
            </div>
        `).join('');
    }

    async function uploadCustomMusicM3U() {
        const fileInput = document.getElementById('customMusicM3UFile');
        const btn = document.getElementById('btnUploadCustomMusic');
        const file = fileInput && fileInput.files && fileInput.files[0];
        if (!file) {
            showToast('Veuillez sélectionner un fichier .m3u ou .m3u8', 'error');
            return;
        }
        if (btn) btn.disabled = true;
        try {
            const formData = new FormData();
            formData.append('file', file);
            const res = await fetch('/admin/api/music-channels/import', {
                method: 'POST',
                body: formData
            });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
            fileInput.value = '';
            showToast(`MUSIC: ${data.added} ajouté(s) (${data.parsed} trouvé(s), ${data.total} total)`, 'success');
            await loadCategories();
            if (typeof loadEPGLiveStreams === 'function') {
                loadEPGLiveStreams();
            }
        } catch (err) {
            showToast('Import failed: ' + err.message, 'error');
        } finally {
            if (btn) btn.disabled = false;
        }
    }

    async function clearCustomMusicChannels() {
        if (!confirm('Supprimer toutes les chaînes MUSIC importées manuellement ?')) return;
        try {
            const res = await fetch('/admin/api/music-channels/custom', { method: 'DELETE' });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
            showToast('Custom MUSIC channels cleared', 'success');
            await loadCategories();
            if (typeof loadEPGLiveStreams === 'function') {
                loadEPGLiveStreams();
            }
        } catch (err) {
            showToast('Failed to clear custom MUSIC channels: ' + err.message, 'error');
        }
    }

    async function deleteMusicChannel(streamId, button) {
        if (!streamId) return;
        if (button) {
            button.disabled = true;
            button.textContent = '...';
        }
        try {
            const res = await fetch(`/admin/api/music-channels/${encodeURIComponent(streamId)}`, { method: 'DELETE' });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
            state.epgLiveStreams = (state.epgLiveStreams || []).filter(s => getEPGCompareStreamID(s) !== String(streamId));
            if (state.epgCompareSelectedStream && getEPGCompareStreamID(state.epgCompareSelectedStream) === String(streamId)) {
                state.epgCompareSelectedStream = null;
            }
            renderEPGProviderTVGuide();
            loadCustomMusicChannels();
            showToast('Channel permanently removed from MUSIC', 'success');
        } catch (err) {
            if (button) {
                button.disabled = false;
                button.textContent = 'DELETE';
            }
            showToast('Failed to delete channel: ' + err.message, 'error');
        }
    }

    const EPG_GUIDE_HOURS = 6;

    function getEPGGuideWindowStart(timestamp = Date.now()) {
        const date = new Date(timestamp);
        date.setMinutes(0, 0, 0);
        return date.getTime();
    }

    function shiftEPGGuideWindow(deltaHours) {
        const base = state.epgGuideWindowStart || getEPGGuideWindowStart();
        state.epgGuideWindowStart = base + deltaHours * 60 * 60 * 1000;
        state.epgGuideWindowPinned = true;
        renderEPGProviderTVGuide();
    }

    function resetEPGGuideWindow() {
        state.epgGuideWindowStart = getEPGGuideWindowStart();
        state.epgGuideWindowPinned = false;
        renderEPGProviderTVGuide();
    }

    function renderEPGGuideTimeScale() {
        const scale = el('epgGuideTimeScale');
        if (!scale) return;
        if (!state.epgGuideWindowStart) state.epgGuideWindowStart = getEPGGuideWindowStart();
        const windowMs = EPG_GUIDE_HOURS * 60 * 60 * 1000;
        const now = Date.now();
        const nowPct = ((now - state.epgGuideWindowStart) / windowMs) * 100;
        const showNow = nowPct >= 0 && nowPct <= 100;
        const ticks = Array.from({length: EPG_GUIDE_HOURS}, (_, index) => {
            const time = new Date(state.epgGuideWindowStart + index * 60 * 60 * 1000).toISOString();
            return `<span class="epg-tv-time-tick">${formatEPGTime(time)}</span>`;
        }).join('');
        scale.innerHTML = `${ticks}${showNow ? `<div class="epg-tv-now-marker" style="left:${nowPct}%"><span>NOW ${formatEPGTime(new Date(now).toISOString())}</span></div>` : ''}`;
    }

    function renderEPGGuideTimeline(schedule) {
        if (!state.epgGuideWindowStart) state.epgGuideWindowStart = getEPGGuideWindowStart();
        const windowStart = state.epgGuideWindowStart;
        const windowEnd = windowStart + EPG_GUIDE_HOURS * 60 * 60 * 1000;
        const now = Date.now();
        const rawNowPct = ((now - windowStart) / (windowEnd - windowStart)) * 100;
        const nowMarkerHtml = (rawNowPct >= 0 && rawNowPct <= 100) ? `<div class="epg-tv-row-now-marker" style="left:${rawNowPct}%"></div>` : '';
        const programmes = (schedule || []).filter(program => {
            const start = new Date(program.start).getTime(), end = new Date(program.end).getTime();
            return Number.isFinite(start) && Number.isFinite(end) && end > windowStart && start < windowEnd;
        });
        if (!programmes.length) {
            const loading = !!schedule?._updating || !schedule?._loadedAt;
            const fallbackProg = !loading ? (schedule?._next || (schedule && schedule.length ? schedule[0] : null)) : null;
            if (fallbackProg) {
                const nextDay = new Date(fallbackProg.start).toLocaleDateString([], { weekday: 'short', month: 'short', day: 'numeric' });
                const nextTime = `${nextDay} · ${formatEPGTime(fallbackProg.start)}–${formatEPGTime(fallbackProg.end)}`;
                const sourceFile = fallbackProg.source_file || '';
                const prefix = new Date(fallbackProg.end).getTime() <= now ? 'Latest' : 'Upcoming';
                const tooltip = `${prefix}: ${fallbackProg.title} · ${nextTime}${fallbackProg.source_url ? ` · ${fallbackProg.source_url}` : ''}`;
                return `<div class="epg-tv-timeline"><div class="epg-tv-program-block epg-tv-program-empty upcoming-epg" title="${escapeHtml(tooltip)}"><strong>${prefix}: ${escapeHtml(fallbackProg.title)}</strong><small>${escapeHtml(nextTime)}</small>${sourceFile ? `<small class="epg-tv-source-file">${escapeHtml(sourceFile)}</small>` : ''}</div>${nowMarkerHtml}</div>`;
            }
            const title = loading ? 'UPDATING XMLTV GUIDE…' : 'NO XMLTV INFORMATION';
            const subtitle = loading ? 'Loading current and upcoming programmes' : 'No XMLTV programme found in cache';
            return `<div class="epg-tv-timeline"><div class="epg-tv-program-block epg-tv-program-empty ${loading ? 'loading-epg' : 'no-epg'}"><strong>${title}</strong><small>${subtitle}</small></div>${nowMarkerHtml}</div>`;
        }
        const blocks = programmes.map(program => {
            const start = new Date(program.start).getTime(), end = new Date(program.end).getTime();
            const left = Math.max(0, (start - windowStart) / (windowEnd - windowStart) * 100);
            const right = Math.min(100, (end - windowStart) / (windowEnd - windowStart) * 100);
            const width = Math.max(0, right - left);
            const isCurrent = start <= now && now < end;
            const sourceFile = program.source_file || '';
            const tooltip = `${program.title || 'NO INFORMATION'} · ${formatEPGTime(program.start)}–${formatEPGTime(program.end)}${program.source_url ? ` · ${program.source_url}` : ''}`;
            return `<div class="epg-tv-program-block ${isCurrent ? 'current' : ''}" style="left:${left}%;width:${width}%" title="${escapeHtml(tooltip)}"><strong>${escapeHtml(program.title || 'NO INFORMATION')}</strong><small>${formatEPGTime(program.start)}–${formatEPGTime(program.end)}</small>${sourceFile ? `<small class="epg-tv-source-file">${escapeHtml(sourceFile)}</small>` : ''}</div>`;
        }).join('');
        return `<div class="epg-tv-timeline">${blocks}${nowMarkerHtml}</div>`;
    }

    function saveEPGGuideSelection() {
        try {
            localStorage.setItem('epgGuideSelection', JSON.stringify({
                country: state.epgGuideSelectedCountry || '',
                category: state.epgGuideSelectedCategory || '',
                expandedCountry: state.epgGuideExpandedCountry || ''
            }));
        } catch (_) {}
    }

    let epgGuideSearchTimer = null;
    function queueEPGProviderTVGuideRender() {
        if (epgGuideSearchTimer) clearTimeout(epgGuideSearchTimer);
        epgGuideSearchTimer = setTimeout(renderEPGProviderTVGuide, 220);
    }

    // "Show channels with no guide data" filter state.
    const EPG_GUIDE_FOUND_LINGER_MS = 30000;
    var epgGuideOnlyMissing = (() => { try { return localStorage.getItem('epgGuideOnlyMissing') === '1'; } catch (_) { return false; } })();
    var epgGuideRevealUntil = {};   // stream id -> timestamp until which a newly-loaded row stays visible
    var epgGuideHideTimers = {};    // stream id -> timeout handle

    function epgGuideHasData(schedule) {
        if (!schedule) return false;
        if (schedule._next || (schedule._upcoming && schedule._upcoming.length > 0)) return true;
        if (!schedule.length) return false;
        const windowStart = state.epgGuideWindowStart || getEPGGuideWindowStart();
        const windowEnd = windowStart + EPG_GUIDE_HOURS * 60 * 60 * 1000;
        return schedule.some(program => {
            const start = new Date(program.start).getTime(), end = new Date(program.end).getTime();
            return Number.isFinite(start) && Number.isFinite(end) && end > windowStart && start < windowEnd;
        });
    }

    function clearEPGGuideFoundTimers() {
        Object.values(epgGuideHideTimers).forEach(clearTimeout);
        epgGuideHideTimers = {};
        epgGuideRevealUntil = {};
    }

    function setEPGGuideOnlyMissing(checked) {
        epgGuideOnlyMissing = !!checked;
        try { localStorage.setItem('epgGuideOnlyMissing', epgGuideOnlyMissing ? '1' : '0'); } catch (_) {}
        clearEPGGuideFoundTimers();
        renderEPGProviderTVGuide();
    }

    function markEPGGuideRowFound(id, row) {
        if (epgGuideRevealUntil[id]) return;
        epgGuideRevealUntil[id] = Date.now() + EPG_GUIDE_FOUND_LINGER_MS;
        row.classList.add('epg-tv-row-found');
        epgGuideHideTimers[id] = setTimeout(() => hideEPGGuideFoundRow(id), EPG_GUIDE_FOUND_LINGER_MS);
    }

    function hideEPGGuideFoundRow(id) {
        delete epgGuideHideTimers[id];
        const rows = el('epgGuideChannelRows');
        if (!epgGuideOnlyMissing || !rows) return;
        const row = rows.querySelector(`[data-guide-stream="${CSS.escape(id)}"]`);
        if (!row) return;
        row.classList.add('epg-tv-row-leaving');
        let removed = false;
        const remove = () => {
            if (removed) return;
            removed = true;
            row.remove();
            if (!rows.querySelector('[data-guide-stream]')) {
                rows.innerHTML = '<div class="epg-tv-empty">Every channel in this view has guide data.</div>';
            }
            const label = el('epgGuideSectionLabel');
            if (label) label.textContent = label.textContent.replace(/· \d+ without guide data$/, `· ${rows.querySelectorAll('[data-guide-stream]').length} without guide data`);
        };
        row.addEventListener('transitionend', event => { if (event.propertyName === 'max-height') remove(); });
        setTimeout(remove, 900);
    }

    function normalizeEPGGuideMatch(value) {
        let s = String(value || '').toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '');
        for (let i = 0; i < 2; i++) {
            s = s.replace(/^\s*(?:\[?\s*)?(?:24\/7|24-7|vip|ppv|ca\/fr|cafr|canada|ca|us|usa|fr|uk|gb|en|qc)\s*(?:\]?\s*)?(?:[-|:]\s*)/i, '');
        }
        s = s.replace(/^\s*24\/7\s+/i, '')
            .replace(/\b(?:hd|fhd|uhd|hevc|h\.?265|4k|1080p|720p|50fps|60fps)\b/gi, '')
            .replace(/\.(?:ca2|us2|fr|uk|gb)$/i, '')
            .replace(/[^a-z0-9]+/g, '');
        const aliases = {
            appletvplus: 'appletv',
            appletvoriginals: 'appletv',
            appletvoriginalsdummy: 'appletv',
            netflixdummy: 'netflix',
            bellnetflix: 'netflix',
            wnbadummy: 'wnba',
            wnbabasketball: 'wnba',
            nbadummy: 'nba',
            nbabasketball: 'nba',
            paramountmoviechannel: 'paramountmovies',
            paramountmoviechanneldummy: 'paramountmovies',
            paramountplusmovies: 'paramountmovies'
        };
        return aliases[s] || s;
    }

    function getEPGGuideSourceOption(stream) {
        const streamID = getEPGCompareStreamID(stream);
        const mappedID = getEPGCompareMapping(stream);
        const preferredSource = state.epgCustomMappingSources?.[streamID] || state.epgCustomMappingSources?.[stream.name] || '';
        const options = state.epgSourceOptions || [];
        let matches = mappedID ? options.filter(option => String(option.id || '').toLowerCase() === String(mappedID).toLowerCase()) : [];
        if (!matches.length) {
            const normalized = normalizeEPGGuideMatch(stream.name);
            if (normalized.length >= 4) {
                matches = options.filter(option => [option.id, ...(option.display_names || option.displayNames || [])]
                    .some(value => normalizeEPGGuideMatch(value) === normalized));
            }
        }
        if (!matches.length) {
            const configuredSource = (state.epgSources || []).find(source => source.id === preferredSource);
            return { epgID: mappedID, sourceID: preferredSource, sourceFile: getEPGGuideSourceFile(configuredSource?.url || '') };
        }
        const region = getEPGGuideCountry(getEPGGuideCategoryName(stream), String(stream.name || ''));
        matches.sort((a, b) => {
            const score = option => (option.source_id === preferredSource ? 100 : 0)
                + (String(option.region || '').toUpperCase() === region ? 20 : 0)
                + (option.current?.title ? 8 : 0)
                + ((option.upcoming || []).length ? 2 : 0);
            return score(b) - score(a);
        });
        const best = matches[0];
        return {
            epgID: best.id || mappedID,
            sourceID: preferredSource || best.source_id || '',
            sourceFile: getEPGGuideSourceFile(best.source_url || '')
        };
    }

    function getEPGGuideSourceFile(sourceURL) {
        try { return new URL(sourceURL, window.location.origin).pathname.split('/').pop() || ''; }
        catch (_) { return String(sourceURL || '').split('/').pop() || ''; }
    }

    async function fetchEPGGuideSchedule(stream) {
        const id = getEPGCompareStreamID(stream);
        const windowStart = state.epgGuideWindowStart || getEPGGuideWindowStart();
        const cached = state.epgGuideSchedules[id];
        const cacheTTL = (cached && cached.length > 0) ? 180000 : 10000;
        if (cached && cached._windowStart === windowStart && cached._loadedAt && Date.now() - cached._loadedAt < cacheTTL) return cached;
        const cacheKey = `${id}@${windowStart}`;
        if (state.epgGuideSchedulePromises[cacheKey]) return state.epgGuideSchedulePromises[cacheKey];
        const source = getEPGGuideSourceOption(stream);
        const params = new URLSearchParams({ channel_name: String(stream.name || ''), stream_id: String(id || ''), from: String(Math.floor(windowStart / 1000)), hours: String(EPG_GUIDE_HOURS) });
        if (source.epgID) params.set('epg_id', source.epgID);
        if (source.sourceID) params.set('source_id', source.sourceID);
        const request = (async () => {
            const response = await fetch(`/admin/api/epg-programme?${params.toString()}`);
            if (!response.ok) throw new Error(`XMLTV schedule unavailable (${response.status})`);
            const data = await response.json();
            const now = Date.now();
            const mapProgramme = (item) => {
                if (!item) return null;
                const start = item.start || '', end = item.end || '';
                const startMS = new Date(start).getTime(), endMS = new Date(end).getTime();
                const sourceURL = item.source_url || '';
                const title = decodeEPGText(item.title || '');
                if (!title || /^(no information|unknown|n\/a)$/i.test(title.trim())) return null;
                return {
                    title, description: decodeEPGText(item.description || ''), start, end,
                    source_name: item.source_name || '', source_url: sourceURL,
                    source_file: getEPGGuideSourceFile(sourceURL) || source.sourceFile,
                    is_current: Number.isFinite(startMS) && Number.isFinite(endMS) && startMS <= now && now < endMS
                };
            };
            const programmes = (data.programmes || []).map(mapProgramme).filter(Boolean);
            const upcomingList = (data.upcoming || []).map(mapProgramme).filter(Boolean);
            const nextItem = mapProgramme(data.next) || upcomingList[0] || null;
            programmes._next = nextItem;
            programmes._upcoming = upcomingList;
            programmes._loadedAt = Date.now();
            programmes._windowStart = windowStart;
            programmes._sourceID = source.sourceID;
            if (state.epgGuideWindowStart === windowStart) state.epgGuideSchedules[id] = programmes;
            return programmes;
        })();
        state.epgGuideSchedulePromises[cacheKey] = request;
        try { return await request; }
        finally { delete state.epgGuideSchedulePromises[cacheKey]; }
    }

    async function loadEPGGuideSchedules(channels) {
        state.epgGuideFetchGeneration++;
        const windowStart = state.epgGuideWindowStart || getEPGGuideWindowStart();
        // Paint a loading state immediately, then fetch every channel in the
        // selected group without waiting for the user to open a row.
        renderEPGProviderTVGuideRowsOnly();
        const pending = channels.filter(stream => {
            const id = getEPGCompareStreamID(stream), cached = state.epgGuideSchedules[id];
            const cacheKey = `${id}@${windowStart}`;
            if (cached && cached._windowStart === windowStart && cached._loadedAt && Date.now() - cached._loadedAt < 180000) return false;
            if (state.epgGuideSchedulePending.has(cacheKey)) return false;
            state.epgGuideSchedulePending.add(cacheKey);
            return true;
        });
        let next = 0;
        const worker = async () => {
            while (next < pending.length) {
                const stream = pending[next++];
                const id = getEPGCompareStreamID(stream);
                const cacheKey = `${id}@${windowStart}`;
                try { await fetchEPGGuideSchedule(stream); }
                catch (_) { const empty = []; empty._loadedAt = Date.now(); empty._windowStart = windowStart; empty._loadError = true; if (state.epgGuideWindowStart === windowStart) state.epgGuideSchedules[id] = empty; }
                finally { state.epgGuideSchedulePending.delete(cacheKey); }
                renderEPGProviderTVGuideRowsOnly();
            }
        };
        await Promise.all(Array.from({length: Math.min(8, pending.length)}, worker));
    }

    function renderEPGProviderTVGuideRowsOnly() {
        const rows = el('epgGuideChannelRows');
        if (!rows) return;
        rows.querySelectorAll('[data-guide-stream]').forEach(row => {
            const id = row.dataset.guideStream;
            const timeline = row.querySelector('.epg-tv-timeline');
            const schedule = state.epgGuideSchedules[id] || [];
            if (timeline) timeline.outerHTML = renderEPGGuideTimeline(schedule);
            if (epgGuideOnlyMissing && epgGuideHasData(state.epgGuideSchedules[id])) markEPGGuideRowFound(id, row);
            row.classList.toggle('selected', !!state.epgCompareSelectedStream && getEPGCompareStreamID(state.epgCompareSelectedStream) === id);
        });
    }

    async function selectEPGGuideChannel(stream) {
        state.epgCompareSelectedStream = stream;
        const categoryName = getEPGGuideCategoryName(stream);
        state.epgGuideSelectedCountry = getEPGGuideCountry(categoryName, String(stream.name || ''));
        state.epgGuideSelectedCategory = String(stream.category_id || stream.categoryId || '');
        state.epgGuideExpandedCountry = state.epgGuideSelectedCountry;
        saveEPGGuideSelection();
        if (el('epgGuideSearch')) el('epgGuideSearch').value = '';
        const providerSearch = el('epgProviderSearch');
        if (providerSearch) providerSearch.value = String(stream.name || '');
        renderEPGProviderTVGuide();
        renderEPGMatchReview();
        playEPGGuidePreview(stream);
        try {
            const schedule = await fetchEPGGuideSchedule(stream);
            if (state.epgCompareSelectedStream && getEPGCompareStreamID(state.epgCompareSelectedStream) === getEPGCompareStreamID(stream)) {
                renderEPGGuideProgramInfo(stream, schedule);
                renderEPGProviderTVGuideRowsOnly();
            }
        } catch (error) {
            el('epgGuideProgramInfo').innerHTML = `<span class="help-text">${escapeHtml(error.message)}</span><h4>${escapeHtml(stream.name || 'Live channel')}</h4><p>Programme information is not available from the provider right now.</p>`;
        }
    }

    function renderEPGGuideProgramInfo(stream, schedule) {
        const selected = (schedule || []).find(program => program.is_current) || (schedule || [])[0] || schedule?._next || null;
        const upcoming = (schedule?._upcoming || []).filter(p => !selected || p.start !== selected.start || p.title !== selected.title).slice(0, 4);
        const upcomingHtml = upcoming.length ? `<div class="epg-tv-upcoming-list">${upcoming.map(p => {
            const day = new Date(p.start).toLocaleDateString([], { weekday: 'short', month: 'short', day: 'numeric' });
            return `<div class="epg-tv-upcoming-item"><span>${escapeHtml(day)} · ${formatEPGTime(p.start)}–${formatEPGTime(p.end)}</span><strong>${escapeHtml(p.title)}</strong></div>`;
        }).join('')}</div>` : '';
        const logo = stream.stream_icon || stream.streamIcon || stream.icon || '';
        const channelTitle = stream.name || 'Live channel';
        const channelInfo = `${getEPGGuideCountry(getEPGGuideCategoryName(stream), String(stream.name || ''))} · ${getEPGGuideSectionLabel(getEPGGuideCategoryName(stream)) || 'Provider channel'}${stream.num ? ` · #${stream.num}` : ''}`;
        const sourceFile = selected?.source_file ? ` · XMLTV: ${selected.source_file}` : '';
        const timeLine = selected
            ? `${formatEPGTime(selected.start)}–${formatEPGTime(selected.end)}${selected.title ? ` · ${selected.title}` : ''} · Preview plays automatically${sourceFile}`
            : `No XMLTV programme in the current ${EPG_GUIDE_HOURS}-hour window · Preview plays automatically${sourceFile}`;
        el('epgGuideProgramInfo').innerHTML = `<div class="epg-tv-program-grid"><div class="epg-tv-program-channel">${logo ? `<img class="epg-tv-program-logo" src="${escapeHtml(logo)}" alt="" referrerpolicy="no-referrer" onerror="this.style.visibility='hidden'">` : ''}<div class="epg-tv-program-channel-text"><h4>${escapeHtml(channelTitle)}</h4><div class="epg-tv-program-meta">${escapeHtml(channelInfo)}</div></div></div><div class="epg-tv-program-epg"><div class="epg-tv-program-meta">${escapeHtml(timeLine)}</div><p>${escapeHtml(selected?.description || 'No programme description is available.')}</p>${upcomingHtml}</div></div>`;
    }

    function stopEPGGuidePreview() {
        if (state.epgGuidePlayer) { try { state.epgGuidePlayer.destroy(); } catch (_) {} state.epgGuidePlayer = null; }
        const video = el('epgGuideVideo');
        if (video) { video.pause(); video.removeAttribute('src'); video.load(); }
    }

    function playEPGGuidePreview(stream) {
        const wrap = el('epgGuidePreviewWrap');
        if (!stream || !wrap) return;
        stopEPGGuidePreview();
        const user = (state.users || []).find(item => item.enabled !== false) || (state.users || [])[0] || {};
        const id = getEPGCompareStreamID(stream);
        const isCustomMusic = Boolean(stream.is_custom_music) || (/^\d+$/.test(String(id)) && Number(id) >= 99000001);
        const baseStreamPath = `/live/${encodeURIComponent(user.username || 'admin')}/${encodeURIComponent(user.password || '')}/${encodeURIComponent(id)}`;
        const url = `${window.location.origin}${baseStreamPath}${isCustomMusic ? '.m3u8' : '.ts'}`;
        wrap.innerHTML = '<video id="epgGuideVideo" autoplay playsinline controls></video>';
        const video = el('epgGuideVideo');
        video.muted = false;
        video.autoplay = true;
        const startPlayback = (playFn) => {
            const p = playFn();
            if (p && typeof p.catch === 'function') {
                p.catch(() => {
                    video.muted = true;
                    playFn().catch(() => {});
                });
            }
        };
        const playWithHLS = (hlsUrl) => {
            if (window.Hls && Hls.isSupported()) {
                try {
                    const hls = new Hls({ enableWorker: true, lowLatencyMode: false });
                    state.epgGuidePlayer = hls;
                    hls.loadSource(hlsUrl);
                    hls.attachMedia(video);
                    hls.on(Hls.Events.MANIFEST_PARSED, () => {
                        startPlayback(() => video.play());
                    });
                    hls.on(Hls.Events.ERROR, (_, data) => {
                        if (data && data.fatal) {
                            if (data.type === Hls.ErrorTypes.NETWORK_ERROR) {
                                hls.startLoad();
                            } else if (data.type === Hls.ErrorTypes.MEDIA_ERROR) {
                                hls.recoverMediaError();
                            }
                        }
                    });
                    return;
                } catch (_) {}
            }
            video.src = hlsUrl;
            startPlayback(() => video.play());
        };
        if (isCustomMusic) {
            playWithHLS(url);
            return;
        }
        if (window.mpegts && mpegts.isSupported()) {
            try {
                state.epgGuidePlayer = mpegts.createPlayer(
                    { type: 'mse', isLive: true, url },
                    {
                        enableWorker: true,
                        enableStashBuffer: true,
                        stashInitialSize: 512,
                        liveBufferLatencyChasing: false,
                        autoCleanupSourceBuffer: true,
                        autoCleanupMaxBackwardDuration: 20,
                        autoCleanupMinBackwardDuration: 10
                    }
                );
                state.epgGuidePlayer.attachMediaElement(video);
                state.epgGuidePlayer.load();
                startPlayback(() => state.epgGuidePlayer.play());
                state.epgGuidePlayer.on(mpegts.Events.ERROR, (errType, errDetail) => {
                    if (errDetail === 'FormatUnsupported' || errType === 'DemuxError') {
                        if (state.epgGuidePlayer) { try { state.epgGuidePlayer.destroy(); } catch (_) {} state.epgGuidePlayer = null; }
                        playWithHLS(`${window.location.origin}${baseStreamPath}.m3u8`);
                    }
                });
            } catch (_) { video.src = url; startPlayback(() => video.play()); }
        } else { video.src = url; startPlayback(() => video.play()); }
    }

    setInterval(() => {
        const dateTime = el('epgGuideDateTime');
        if (dateTime && el('epgProviderTVGuide')) {
            dateTime.textContent = new Date().toLocaleString([], {weekday:'short', month:'short', day:'numeric', hour:'2-digit', minute:'2-digit'});
            const currentWindow = getEPGGuideWindowStart();
            if (!state.epgGuideWindowPinned && state.epgGuideWindowStart && currentWindow !== state.epgGuideWindowStart) {
                state.epgGuideWindowStart = currentWindow;
                state.epgGuideSchedules = {};
                renderEPGProviderTVGuide();
            } else {
                renderEPGGuideTimeScale();
                renderEPGProviderTVGuideRowsOnly();
            }
        }
    }, 60000);

    function getEPGCompareMapping(stream) {
        const streamID = getEPGCompareStreamID(stream);
        const mappings = state.epgCustomMappings || {};
        if (Object.prototype.hasOwnProperty.call(mappings, streamID)) return String(mappings[streamID] || '');
        const name = String(stream.name || '');
        if (Object.prototype.hasOwnProperty.call(mappings, name)) return String(mappings[name] || '');
        return String(stream.epg_channel_id || '');
    }

    async function parseEPGJSONResponse(res, label) {
        const text = await res.text();
        if (!text || !text.trim()) {
            throw new Error(`${label} returned an empty response (HTTP ${res.status})`);
        }
        try {
            return JSON.parse(text);
        } catch (err) {
            throw new Error(`${label} returned invalid JSON: ${err.message}`);
        }
    }

    function buildUniqueCatalogFromOptions(options) {
        const seen = new Set();
        const unique = [];
        for (const ch of (options || [])) {
            if (!ch || !ch.id || seen.has(ch.id)) continue;
            seen.add(ch.id);
            unique.push({ id: ch.id, display_names: ch.display_names || [], icon: ch.icon || '' });
        }
        return unique;
    }

    async function loadEPGMatchReview() {
        const status = el('epgMatchReviewStatus');
        const button = el('btnLoadEPGMatchReview');
        if (button) button.disabled = true;
        if (status) status.textContent = 'Loading provider channels and XMLTV catalogue…';
        try {
            if (!state.users || !state.users.length) {
                loadUsers().catch(() => {});
            }
            const [mappingsRes, optionsRes, streamsRes] = await Promise.all([
                fetch('/admin/api/epg-mappings'),
                fetch('/admin/api/epg-channel-options'),
                fetch('/admin/api/epg-live-streams')
            ]);
            if (!mappingsRes.ok || !optionsRes.ok) throw new Error('Could not load the XMLTV catalogue or saved matches');
            if (!streamsRes.ok) {
                const errText = await streamsRes.text().catch(() => '');
                throw new Error(`Could not load live IPTV channels (HTTP ${streamsRes.status}${errText ? `: ${errText}` : ''})`);
            }
            const [mappingsData, optionsData, streamsData] = await Promise.all([
                parseEPGJSONResponse(mappingsRes, 'EPG mappings'),
                parseEPGJSONResponse(optionsRes, 'XMLTV options'),
                parseEPGJSONResponse(streamsRes, 'Live IPTV channels')
            ]);
            state.epgCustomMappings = mappingsData.mappings || {};
            state.epgCustomMappingSources = mappingsData.sources || {};
            state.epgCustomMappingUpdated = mappingsData.updated || {};
            state.epgCustomOffsets = mappingsData.offsets || {};
            state.epgSourceOptions = optionsData.channels || [];
            state.epgCatalog = buildUniqueCatalogFromOptions(state.epgSourceOptions);
            state.epgLiveStreams = Array.isArray(streamsData) ? streamsData : [];
            if (state.epgSourceOptions.length && !state.epgCompareSelectedChannel) state.epgCompareSelectedChannel = state.epgSourceOptions[0];
            renderEPGMatchReview();
            renderEPGProviderTVGuide();
            state.epgMatchReviewLoaded = true;
            loadEPGSources().catch(() => {});
            if (!state.epgSourceOptions.length) {
                if (status) status.textContent = `${state.epgLiveStreams.length} provider channels · waiting for the XMLTV index…`;
                pollEPGMatchReviewIndex();
            } else {
                if (status) status.textContent = `${state.epgLiveStreams.length} provider channels · ${state.epgCatalog.length} XMLTV channels indexed`;
            }
        } catch (error) {
            if (status) status.textContent = `Unable to load matching data: ${error.message}`;
            console.error('Error loading EPG match review:', error);
        } finally {
            if (button) button.disabled = false;
        }
    }

    function pollEPGMatchReviewIndex() {
        if (epgReviewIndexPoller) return;
        let attempts = 0;
        let idleChecks = 0;
        let inFlight = false;
        epgReviewIndexPoller = setInterval(async () => {
            if (inFlight) return;
            inFlight = true;
            attempts++;
            try {
                const sourcesResponse = await fetch('/admin/api/epg-sources');
                const sourcesData = sourcesResponse.ok ? await sourcesResponse.json() : {};
                if (sourcesData.is_refreshing) {
                    if (attempts > 60) { clearInterval(epgReviewIndexPoller); epgReviewIndexPoller = null; }
                    return;
                }
                idleChecks++;
                const optionsResponse = await fetch('/admin/api/epg-channel-options');
                if (!optionsResponse.ok) throw new Error('XMLTV index is not ready');
                const optionsData = await optionsResponse.json();
                state.epgSourceOptions = optionsData.channels || [];
                state.epgCatalog = buildUniqueCatalogFromOptions(state.epgSourceOptions);
                if (!state.epgCompareSelectedChannel && state.epgSourceOptions.length) state.epgCompareSelectedChannel = state.epgSourceOptions[0];
                if (state.epgSourceOptions.length) {
                    renderEPGMatchReview();
                    state.epgGuideSchedules = {};
                    renderEPGProviderTVGuide();
                    loadEPGSources().catch(() => {});
                    const status = el('epgMatchReviewStatus');
                    if (status) status.textContent = `${state.epgLiveStreams.length} provider channels · ${state.epgCatalog.length} XMLTV channels indexed`;
                    clearInterval(epgReviewIndexPoller);
                    epgReviewIndexPoller = null;
                } else if (idleChecks >= 2) {
                    const status = el('epgMatchReviewStatus');
                    if (status) status.textContent = `${state.epgLiveStreams.length} provider channels · no XMLTV channels available yet`;
                    clearInterval(epgReviewIndexPoller);
                    epgReviewIndexPoller = null;
                }
            } catch (_) {
                if (attempts > 8) { clearInterval(epgReviewIndexPoller); epgReviewIndexPoller = null; }
            } finally {
                inFlight = false;
            }
        }, 2000);
    }

    function matchesAllQueryTokens(text, query) {
        const tokens = String(query || '').trim().toLowerCase().split(/\s+/).filter(Boolean);
        if (!tokens.length) return true;
        const haystack = String(text || '').toLowerCase();
        return tokens.every(tok => haystack.includes(tok));
    }

    function renderEPGMatchReview() {
        const providerResults = el('epgProviderResults');
        const catalogResults = el('epgCatalogResults');
        if (!providerResults || !catalogResults) return;
        const providerQuery = (el('epgProviderSearch')?.value || '').trim().toLowerCase();
        const catalogQuery = (el('epgCatalogSearch')?.value || '').trim().toLowerCase();
        const providerMatches = (state.epgLiveStreams || []).filter(stream => {
            const region = getEPGCompareCategory(stream);
            return matchesAllQueryTokens(`${stream.name || ''} ${getEPGCompareStreamID(stream)} ${region}`, providerQuery);
        }).slice(0, 100);
        const catalogFiltered = (state.epgSourceOptions || []).filter(channel => {
            const text = [channel.id, ...(channel.display_names || []), channel.source_name, channel.source_url].join(' ');
            return matchesAllQueryTokens(text, catalogQuery);
        });
        if (catalogQuery) {
            catalogFiltered.sort((a, b) => {
                const aText = [a.id, ...(a.display_names || [])].join(' ').toLowerCase();
                const bText = [b.id, ...(b.display_names || [])].join(' ').toLowerCase();
                const aExact = aText.includes(catalogQuery) ? 1 : 0;
                const bExact = bText.includes(catalogQuery) ? 1 : 0;
                return bExact - aExact;
            });
        }
        const catalogMatches = catalogFiltered.slice(0, 100);

        providerResults.innerHTML = providerMatches.length ? providerMatches.map(stream => {
            const id = getEPGCompareStreamID(stream);
            const category = getEPGCompareCategory(stream);
            const mappedID = getEPGCompareMapping(stream);
            const selected = state.epgCompareSelectedStream && getEPGCompareStreamID(state.epgCompareSelectedStream) === id;
            return `<button type="button" class="epg-match-option ${selected ? 'selected' : ''}" data-provider-id="${escapeHtml(id)}"><span><strong>${escapeHtml(stream.name || `Stream ${id}`)}</strong><small>${category ? `Group / region: ${escapeHtml(category)}` : 'Country/region not supplied by provider'} · ${mappedID ? `EPG: ${escapeHtml(mappedID)}` : 'No current match'}</small></span>${selected ? '<span class="url-pill online">Selected</span>' : ''}</button>`;
        }).join('') : '<div class="empty-state" style="padding:14px;">No provider channels found.</div>';

        catalogResults.innerHTML = catalogMatches.length ? catalogMatches.map(channel => {
            const name = (channel.display_names && channel.display_names.length) ? channel.display_names[0] : channel.id;
            const selected = state.epgCompareSelectedChannel && state.epgCompareSelectedChannel.id === channel.id && state.epgCompareSelectedChannel.source_id === channel.source_id;
            const now = channel.current ? `${formatEPGTime(channel.current.start)}–${formatEPGTime(channel.current.end)} · ${channel.current.title}` : 'NO INFORMATION at current time';
            const sourceFile = String(channel.source_url || '').split('/').pop() || channel.source_name || 'XMLTV source';
            return `<button type="button" class="epg-match-option ${selected ? 'selected' : ''}" data-epg-id="${escapeHtml(channel.id)}" data-source-id="${escapeHtml(channel.source_id)}"><span><strong>${escapeHtml(name)} <span class="url-pill">${escapeHtml(channel.region || 'Other')}</span></strong><small><code>${escapeHtml(channel.id)}</code></small><small class="epg-option-now">${escapeHtml(now)}</small><small class="epg-option-source">${escapeHtml(sourceFile)}</small></span>${selected ? '<span class="url-pill online">Selected</span>' : ''}</button>`;
        }).join('') : '<div class="empty-state" style="padding:14px;">No XMLTV channels found.</div>';

        providerResults.querySelectorAll('[data-provider-id]').forEach(button => button.addEventListener('click', () => {
            const stream = (state.epgLiveStreams || []).find(item => getEPGCompareStreamID(item) === button.dataset.providerId);
            if (stream) selectEPGGuideChannel(stream);
        }));
        catalogResults.querySelectorAll('[data-epg-id]').forEach(button => button.addEventListener('click', () => {
            state.epgCompareSelectedChannel = (state.epgSourceOptions || []).find(channel => channel.id === button.dataset.epgId && channel.source_id === button.dataset.sourceId) || null;
            renderEPGMatchReview();
        }));

        const stream = state.epgCompareSelectedStream;
        const channel = state.epgCompareSelectedChannel;
        const currentMapping = stream ? getEPGCompareMapping(stream) : '';
        el('epgSelectedXMLTV').textContent = channel ? ((channel.display_names && channel.display_names[0]) || channel.id) : 'Select an XMLTV channel';
        el('epgSelectedXMLTVId').textContent = channel ? channel.id : '';
        el('btnSaveEPGMatchReview').disabled = !(stream && channel);
        el('btnRemoveEPGMatchReview').disabled = !(stream && currentMapping);
        if (channel && `${channel.source_id}|${channel.id}` !== epgReviewProgrammeID) {
            epgReviewProgrammeID = `${channel.source_id}|${channel.id}`;
            renderEPGSelectedSourceGuide(channel);
        } else if (!channel) {
            epgReviewProgrammeID = '';
            el('epgCurrentProgram').innerHTML = '<span class="help-text">Select an XMLTV channel to see the current programme and source file.</span>';
        }
    }

    let epgReviewProgrammeID = '';
    let epgReviewIndexPoller = null;
    let epgScheduleSearchTimer = null;
    let epgScheduleSearchAbort = null;
    state.epgScheduleSearchResults = [];

    function onEPGScheduleSearchInput() {
        clearTimeout(epgScheduleSearchTimer);
        const query = (el('epgScheduleSearch')?.value || '').trim();
        if (!query) {
            state.epgScheduleSearchResults = [];
            if (el('epgScheduleSearchStatus')) el('epgScheduleSearchStatus').textContent = '';
            const container = el('epgScheduleResults');
            if (container) container.innerHTML = '<div class="empty-state" style="padding:14px;">Type words from a programme title or description to find matching XMLTV guides in the 3-hour block.</div>';
            return;
        }
        epgScheduleSearchTimer = setTimeout(() => searchEPGScheduleProgrammes(query), 280);
    }

    async function searchEPGScheduleProgrammes(query) {
        const container = el('epgScheduleResults');
        const status = el('epgScheduleSearchStatus');
        if (!container) return;
        if (epgScheduleSearchAbort) epgScheduleSearchAbort.abort();
        epgScheduleSearchAbort = new AbortController();
        const windowStart = state.epgGuideWindowStart || getEPGGuideWindowStart();
        if (status) status.textContent = 'Searching 3h XMLTV guides…';
        container.innerHTML = '<div class="empty-state" style="padding:14px;"><span class="spinner"></span> Searching XMLTV programmes…</div>';
        try {
            const params = new URLSearchParams({
                q: query,
                from: String(Math.floor(windowStart / 1000)),
                hours: '3'
            });
            const res = await fetch(`/admin/api/epg-search-programmes?${params.toString()}`, { signal: epgScheduleSearchAbort.signal });
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            state.epgScheduleSearchResults = data.results || [];
            if (status) status.textContent = `${state.epgScheduleSearchResults.length} XMLTV channel${state.epgScheduleSearchResults.length === 1 ? '' : 's'} found`;
            renderEPGScheduleResults();
        } catch (err) {
            if (err.name === 'AbortError') return;
            if (status) status.textContent = 'Search failed';
            container.innerHTML = `<div class="empty-state" style="padding:14px;">Failed to search programmes: ${escapeHtml(err.message)}</div>`;
        }
    }

    function renderEPGScheduleResults() {
        const container = el('epgScheduleResults');
        if (!container) return;
        const results = state.epgScheduleSearchResults || [];
        if (!results.length) {
            container.innerHTML = '<div class="empty-state" style="padding:14px;">No XMLTV guides matched that programme in the 3-hour block.</div>';
            return;
        }
        container.innerHTML = results.map(channel => {
            const name = (channel.display_names && channel.display_names.length) ? channel.display_names[0] : channel.id;
            const selected = state.epgCompareSelectedChannel && state.epgCompareSelectedChannel.id === channel.id && state.epgCompareSelectedChannel.source_id === channel.source_id;
            const sourceFile = String(channel.source_url || '').split('/').pop() || channel.source_name || 'XMLTV source';
            const matchesHtml = (channel.matches || []).slice(0, 3).map(m => `${formatEPGTime(m.start)}–${formatEPGTime(m.end)} · ${m.title}`).join(' | ');
            return `<button type="button" class="epg-match-option ${selected ? 'selected' : ''}" data-sched-epg-id="${escapeHtml(channel.id)}" data-sched-source-id="${escapeHtml(channel.source_id)}"><span><strong>${escapeHtml(name)} <span class="url-pill">${escapeHtml(channel.region || 'Other')}</span></strong><small><code>${escapeHtml(channel.id)}</code> · ${escapeHtml(sourceFile)}</small><small class="epg-option-now">${escapeHtml(matchesHtml)}</small></span>${selected ? '<span class="url-pill online">Selected</span>' : ''}</button>`;
        }).join('');

        container.querySelectorAll('[data-sched-epg-id]').forEach(button => button.addEventListener('click', () => {
            const epgId = button.dataset.schedEpgId;
            const sourceId = button.dataset.schedSourceId;
            const existing = (state.epgSourceOptions || []).find(ch => ch.id === epgId && ch.source_id === sourceId);
            const hit = (state.epgScheduleSearchResults || []).find(ch => ch.id === epgId && ch.source_id === sourceId);
            if (hit) {
                const nowMs = Date.now();
                const currentMatch = (hit.matches || []).find(m => new Date(m.start).getTime() <= nowMs && nowMs < new Date(m.end).getTime()) || null;
                const upcomingMatches = (hit.matches || []).filter(m => new Date(m.start).getTime() > nowMs);
                const base = existing || hit;
                state.epgCompareSelectedChannel = {
                    ...base,
                    current: base.current || currentMatch,
                    upcoming: (base.upcoming && base.upcoming.length) ? base.upcoming : upcomingMatches
                };
            } else if (existing) {
                state.epgCompareSelectedChannel = existing;
            }
            epgReviewProgrammeID = '';
            renderEPGMatchReview();
            renderEPGScheduleResults();
        }));
    }
    function formatEPGTime(value) {
        const date = new Date(value);
        return Number.isNaN(date.getTime()) ? '--:--' : date.toLocaleTimeString([], {hour:'2-digit', minute:'2-digit'});
    }
    function renderEPGProgramRows(programmes, sourceLabel) {
        if (!programmes || !programmes.length) return `<span class="url-pill offline epg-guide-placeholder">NO INFORMATION for the current time</span><div class="epg-guide-source">${escapeHtml(sourceLabel || '')}</div>`;
        const hasCurrent = programmes.some(programme => programme.is_current);
        const noCurrent = hasCurrent ? '' : '<span class="url-pill offline epg-guide-placeholder">NO INFORMATION for the current time</span>';
        return noCurrent + programmes.map((programme, index) => `<div class="epg-guide-row"><span class="epg-guide-time">${programme.is_current ? 'CURRENT · ' : (index === 0 && !hasCurrent ? 'NEXT · ' : '')}${formatEPGTime(programme.start)}–${formatEPGTime(programme.end)}</span><strong class="epg-guide-title">${escapeHtml(programme.title || 'NO INFORMATION')}</strong></div>`).join('') + `<div class="epg-guide-source">${escapeHtml(sourceLabel || '')}</div>`;
    }
    function renderEPGSelectedSourceGuide(channel) {
        const programmes = [];
        if (channel.current) programmes.push({ ...channel.current, is_current: true });
        programmes.push(...(channel.upcoming || []));
        const name = channel.display_names?.[0] || channel.id;
        const sourceFile = String(channel.source_url || '').split('/').pop() || channel.source_name || 'XMLTV source';
        el('epgSelectedGuideHeading').textContent = `XMLTV guide · ${channel.region || 'Other'}`;
        el('epgCurrentProgram').innerHTML = `<div class="help-text">${escapeHtml(name)} · ${escapeHtml(channel.id)}</div>${renderEPGProgramRows(programmes, `${channel.source_name || 'Source'} · ${sourceFile}`)}`;
    }
    function decodeEPGText(value) {
        const raw = String(value || '');
        try {
            const bytes = Uint8Array.from(atob(raw), character => character.charCodeAt(0));
            const decoded = new TextDecoder('utf-8', {fatal:true}).decode(bytes);
            return /[\u0000-\u0008\u000B\u000C\u000E-\u001F]/.test(decoded) ? raw : decoded;
        } catch (_) { return raw; }
    }

    async function saveEPGMatchReviewMappings() {
        const res = await fetch('/admin/api/epg-mappings', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ mappings: state.epgCustomMappings || {}, sources: state.epgCustomMappingSources || {} })
        });
        if (!res.ok) throw new Error(await res.text());
        const data = await res.json();
        state.epgCustomMappings = data.mappings || state.epgCustomMappings;
        state.epgCustomMappingSources = data.sources || state.epgCustomMappingSources;
        state.epgCustomMappingUpdated = data.updated || state.epgCustomMappingUpdated;
        const mappingModal = el('epgMappingModal');
        if (mappingModal && mappingModal.style.display === 'flex') renderEPGMappingsTable();
        renderEPGMatchReview();
    }

    async function saveEPGMatchReviewAssociation() {
        const stream = state.epgCompareSelectedStream;
        const channel = state.epgCompareSelectedChannel;
        if (!stream || !channel) return;
        const streamID = getEPGCompareStreamID(stream);
        const saveBtn = el('btnSaveEPGMatchReview');
        const removeBtn = el('btnRemoveEPGMatchReview');
        const actionStatus = el('epgMatchActionStatus');
        const origSaveHtml = saveBtn ? saveBtn.innerHTML : '';

        state.epgCustomMappings[streamID] = channel.id;
        state.epgCustomMappingSources[streamID] = channel.source_id;

        if (saveBtn) {
            saveBtn.disabled = true;
            saveBtn.innerHTML = '<span class="spinner" style="width:14px;height:14px;border-width:2px;"></span><span>Associating…</span>';
        }
        if (removeBtn) removeBtn.disabled = true;
        if (actionStatus) actionStatus.innerHTML = '<span class="spinner" style="width:12px;height:12px;border-width:2px;vertical-align:middle;margin-right:6px;"></span>Associating channel &amp; loading XMLTV guide…';

        const guideWindow = state.epgGuideWindowStart || getEPGGuideWindowStart();
        const updatingSchedule = [];
        updatingSchedule._updating = true;
        updatingSchedule._windowStart = guideWindow;
        state.epgGuideSchedules[streamID] = updatingSchedule;
        state.epgGuideSchedulePending.delete(`${streamID}@${guideWindow}`);
        renderEPGProviderTVGuideRowsOnly();
        const guideRow = el('epgGuideChannelRows')?.querySelector(`[data-guide-stream="${CSS.escape(streamID)}"]`);
        if (guideRow) guideRow.scrollIntoView({ block: 'nearest' });

        try {
            await saveEPGMatchReviewMappings();
            const updatedSchedule = await fetchEPGGuideSchedule(stream);
            renderEPGGuideProgramInfo(stream, updatedSchedule);
            renderEPGProviderTVGuideRowsOnly();
            if (actionStatus) actionStatus.textContent = `Associated with ${channel.id}`;
            showToast(`Associated ${stream.name || 'channel'} with ${channel.id}`, 'success');
        } catch (error) {
            if (actionStatus) actionStatus.textContent = '';
            showToast(`Failed to save EPG match: ${error.message}`, 'error');
        } finally {
            if (saveBtn) saveBtn.innerHTML = origSaveHtml;
            renderEPGMatchReview();
        }
    }

    async function removeEPGMatchReviewAssociation() {
        const stream = state.epgCompareSelectedStream;
        if (!stream) return;
        const streamID = getEPGCompareStreamID(stream);
        state.epgCustomMappings[streamID] = '';
        delete state.epgCustomMappingSources[streamID];
        try {
            await saveEPGMatchReviewMappings();
            const guideWindow = state.epgGuideWindowStart || getEPGGuideWindowStart();
            state.epgGuideSchedulePending.delete(`${streamID}@${guideWindow}`);
            const updatedSchedule = await fetchEPGGuideSchedule(stream);
            renderEPGGuideProgramInfo(stream, updatedSchedule);
            renderEPGProviderTVGuideRowsOnly();
            showToast('EPG match removed. Automatic matching is disabled for this stream.', 'success');
        } catch (error) {
            showToast(`Failed to remove EPG match: ${error.message}`, 'error');
        }
    }

    state.epgCatalog = [];
    state.epgCustomMappings = {};
    state.epgLiveStreams = [];

    async function openEPGMappingModal() {
        const modal = el('epgMappingModal');
        if (!modal) return;
        modal.style.display = 'flex';
        el('epgMappingTableBody').innerHTML = `<tr><td colspan="4" style="text-align:center; padding:2rem; color:var(--text-secondary);"><span class="spinner"></span> Loading live channels &amp; EPG catalog...</td></tr>`;

        try {
            const [catRes, mapRes, stRes] = await Promise.all([
                fetch('/admin/api/epg-channels'),
                fetch('/admin/api/epg-mappings'),
                fetch('/admin/api/epg-live-streams')
            ]);
            if (catRes.ok) {
                const catData = await catRes.json();
                state.epgCatalog = catData.channels || [];
                const dl = el('epgCatalogDatalist');
                if (dl) {
                    dl.innerHTML = state.epgCatalog.map(ch => {
                        const name = (ch.display_names && ch.display_names.length > 0) ? ch.display_names[0] : ch.id;
                        return `<option value="${escapeHtml(ch.id)}">${escapeHtml(name)} (${escapeHtml(ch.id)})</option>`;
                    }).join('');
                }
            }
            if (mapRes.ok) {
                const mapData = await mapRes.json();
                state.epgCustomMappings = mapData.mappings || {};
                state.epgCustomMappingSources = mapData.sources || {};
            }
            if (stRes.ok) {
                const stData = await stRes.json();
                if (Array.isArray(stData)) state.epgLiveStreams = stData;
            }

            renderEPGMappingsTable();
        } catch (e) {
            console.error('Error loading EPG mapping data:', e);
            el('epgMappingTableBody').innerHTML = `<tr><td colspan="4" style="text-align:center; padding:2rem; color:var(--danger);">Failed to load EPG data: ${escapeHtml(e.message)}</td></tr>`;
        }
    }

    function closeEPGMappingModal() {
        const modal = el('epgMappingModal');
        if (modal) modal.style.display = 'none';
    }

    function renderEPGMappingsTable() {
        const tbody = el('epgMappingTableBody');
        if (!tbody) return;

        const filter = (el('epgMapFilterInput')?.value || '').trim().toLowerCase();
        let streams = state.epgLiveStreams || [];

        if (filter) {
            streams = streams.filter(s => {
                const name = String(s.name || '').toLowerCase();
                const id = String(s.stream_id || '');
                const epg = String(s.epg_channel_id || '').toLowerCase();
                return name.includes(filter) || id.includes(filter) || epg.includes(filter);
            });
        }

        const statsEl = el('epgMapStats');
        if (statsEl) {
            statsEl.textContent = `Showing ${streams.length} of ${(state.epgLiveStreams || []).length} channels`;
        }

        if (streams.length === 0) {
            tbody.innerHTML = `<tr><td colspan="4" style="text-align:center; padding:2rem; color:var(--text-secondary);">No channels found matching "${escapeHtml(filter)}".</td></tr>`;
            return;
        }

        tbody.innerHTML = streams.map(s => {
            const streamId = String(s.stream_id || '');
            const name = String(s.name || '');
            const autoEPG = String(s.epg_channel_id || '');
            const customOverride = state.epgCustomMappings[streamId] || state.epgCustomMappings[name] || '';
            const hasDisabledAutoMatch = Object.prototype.hasOwnProperty.call(state.epgCustomMappings, streamId) && state.epgCustomMappings[streamId] === '';

            const statusBadge = customOverride
                ? `<span class="url-pill active" title="Manual override active">VPS Override: ${escapeHtml(customOverride)}</span>`
                : (hasDisabledAutoMatch ? `<span class="url-pill offline">Auto-match disabled</span>` : (autoEPG ? `<span class="url-pill online">${escapeHtml(autoEPG)}</span>` : `<span class="url-pill offline">No Match</span>`));

            return `
                <tr>
                    <td><strong style="color:var(--text-primary);">${escapeHtml(name)}</strong></td>
                    <td class="mono" style="color:var(--text-secondary);">${escapeHtml(streamId)}</td>
                    <td>${statusBadge}</td>
                    <td>
                        <div style="display:flex; gap:6px; align-items:center;">
                            <input type="text" list="epgCatalogDatalist" class="form-control epg-override-input"
                                data-stream-id="${escapeHtml(streamId)}"
                                data-channel-name="${escapeHtml(name)}"
                                value="${escapeHtml(hasDisabledAutoMatch ? '' : (customOverride || (autoEPG ? autoEPG : '')))}"
                                placeholder="e.g. RDS.ca or CBFTDT.ca"
                                style="padding:7px 10px; font-size:var(--text-secondary); flex:1;"
                                onchange="recordEPGMappingChange('${escapeJs(streamId)}', this.value)">
                            ${(customOverride || hasDisabledAutoMatch) ? `<button type="button" class="btn btn-danger btn-sm" title="Reset to auto-match" onclick="resetEPGOverride('${escapeJs(streamId)}')">${icon('x', 13)}</button>` : ''}
                        </div>
                    </td>
                </tr>
            `;
        }).join('');
    }

    function recordEPGMappingChange(streamId, val) {
        val = val.trim();
        if (val) {
            state.epgCustomMappings[streamId] = val;
        } else {
            delete state.epgCustomMappings[streamId];
        }
        renderEPGMappingsTable();
    }

    function resetEPGOverride(streamId) {
        delete state.epgCustomMappings[streamId];
        renderEPGMappingsTable();
    }

    async function saveEPGMappings() {
        document.querySelectorAll('.epg-override-input').forEach(inp => {
            const sid = inp.getAttribute('data-stream-id');
            const val = inp.value.trim();
            if (sid && val) {
                state.epgCustomMappings[sid] = val;
            }
        });

        try {
            const res = await fetch('/admin/api/epg-mappings', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ mappings: state.epgCustomMappings })
            });
            if (res.ok) {
                showToast('EPG Mappings saved on VPS!', 'success');
                closeEPGMappingModal();
                await loadEPGSources();
            } else {
                showToast('Failed to save mappings: ' + (await res.text()), 'error');
            }
        } catch (e) {
            showToast('Network error saving mappings: ' + e.message, 'error');
        }
    }

    async function exportMissingEPG() {
        const btn = el('btnExportMissingEPG');
        if (btn) btn.disabled = true;
        try {
            const res = await fetch('/admin/api/epg-missing-export');
            if (!res.ok) {
                let errMsg = `HTTP ${res.status}`;
                try {
                    const errJson = await res.json();
                    if (errJson && errJson.error) errMsg = errJson.error;
                } catch (_) {}
                throw new Error(errMsg);
            }
            const data = await res.json();
            const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = 'epg_missing_channels.json';
            document.body.appendChild(a);
            a.click();
            a.remove();
            URL.revokeObjectURL(url);
            showToast(`Exported ${data.missing_count ?? 0} missing EPG channels (out of ${data.total_live_channels ?? 0})`, 'success');
        } catch (e) {
            showToast('Failed to export missing EPG channels: ' + e.message, 'error');
        } finally {
            if (btn) btn.disabled = false;
        }
    }

    // Keyboard Escape to close open modals
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
            closeProviderModal();
            closeUserModal();
            StreamInspector.close();
            closeUpdateModal();
            closeGluetunLogsModal();
            closeEPGMappingModal();
        }
    });

    // =========================================================
    // 13. INITIALIZATION
    // =========================================================
    (async function init() {
        hydrateIcons();
        ThemeManager.init();
        restoreCachedGluetunCreds();
        await Promise.allSettled([
            loadProviders(),
            loadCategories(true),
            loadUsers(),
            loadStreams(),
            loadVpnProxy()
        ]);
        toggleStreamAutoRefresh();
        checkVersionStatus();
        setInterval(checkVersionStatus, 10 * 60 * 1000);
    })();
