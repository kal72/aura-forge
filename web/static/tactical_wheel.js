// Aura Tactical — Interactive Orbital Ship Fitting Wheel + 2D Tactical Radar Engine
// Pure Alpine.js + SVG Radial Geometry + HTML5 Canvas (Zero external build dependencies)
(function () {
	const FACTION_PALETTE = {
		amarr:      { glow: 'rgba(245, 158, 11, 0.42)', rim: '#fbbf24', nebula: 'radial-gradient(circle at 50% 45%, rgba(217,119,6,0.34), rgba(120,53,15,0.22) 48%, rgba(11,13,26,0.94) 82%)' },
		caldari:    { glow: 'rgba(56, 189, 248, 0.38)', rim: '#38bdf8', nebula: 'radial-gradient(circle at 50% 45%, rgba(14,165,233,0.30), rgba(30,58,138,0.22) 48%, rgba(11,13,26,0.94) 82%)' },
		gallente:   { glow: 'rgba(52, 211, 153, 0.38)', rim: '#34d399', nebula: 'radial-gradient(circle at 50% 45%, rgba(16,185,129,0.28), rgba(6,78,59,0.24) 48%, rgba(11,13,26,0.94) 82%)' },
		minmatar:   { glow: 'rgba(251, 146, 60, 0.38)', rim: '#fb923c', nebula: 'radial-gradient(circle at 50% 45%, rgba(234,88,12,0.30), rgba(124,45,18,0.24) 48%, rgba(11,13,26,0.94) 82%)' },
		triglavian: { glow: 'rgba(244, 63, 94, 0.44)',  rim: '#f43f5e', nebula: 'radial-gradient(circle at 50% 45%, rgba(225,29,72,0.34), rgba(88,28,135,0.24) 48%, rgba(11,13,26,0.94) 82%)' },
		neutral:    { glow: 'rgba(139, 92, 246, 0.40)', rim: '#a78bfa', nebula: 'radial-gradient(circle at 50% 45%, rgba(124,58,237,0.30), rgba(49,46,129,0.24) 48%, rgba(11,13,26,0.94) 82%)' },
	};

	function degToRad(deg) {
		return (deg * Math.PI) / 180;
	}

	function polarPoint(cx, cy, r, deg) {
		const a = degToRad(deg);
		return { x: cx + r * Math.cos(a), y: cy + r * Math.sin(a) };
	}

	// Builds an exact curved-trapezoid (annular sector) SVG path between rIn and rOut from startDeg to endDeg.
	function annularSectorPath(cx, cy, rIn, rOut, startDeg, endDeg) {
		const p1 = polarPoint(cx, cy, rOut, startDeg);
		const p2 = polarPoint(cx, cy, rOut, endDeg);
		const p3 = polarPoint(cx, cy, rIn, endDeg);
		const p4 = polarPoint(cx, cy, rIn, startDeg);
		const largeArc = (endDeg - startDeg) > 180 ? 1 : 0;
		return [
			`M ${p1.x.toFixed(2)} ${p1.y.toFixed(2)}`,
			`A ${rOut} ${rOut} 0 ${largeArc} 1 ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`,
			`L ${p3.x.toFixed(2)} ${p3.y.toFixed(2)}`,
			`A ${rIn} ${rIn} 0 ${largeArc} 0 ${p4.x.toFixed(2)} ${p4.y.toFixed(2)}`,
			'Z',
		].join(' ');
	}

	function buildTickSegments(cx, cy, rInner, rOuter, startDeg, endDeg, count, fillPct) {
		const segs = [];
		const clamped = Math.max(0, Math.min(100, Number(fillPct) || 0));
		const activeCount = Math.round((clamped / 100) * count);
		const step = (endDeg - startDeg) / Math.max(count - 1, 1);
		for (let i = 0; i < count; i++) {
			const deg = startDeg + i * step;
			const p1 = polarPoint(cx, cy, rInner, deg);
			const p2 = polarPoint(cx, cy, rOuter, deg);
			segs.push({
				x1: p1.x.toFixed(1),
				y1: p1.y.toFixed(1),
				x2: p2.x.toFixed(1),
				y2: p2.y.toFixed(1),
				active: i < activeCount,
			});
		}
		return segs;
	}

	function formatISK(val) {
		const v = Number(val) || 0;
		const abs = Math.abs(v);
		if (abs >= 1e9) return (v / 1e9).toFixed(2) + 'B ISK';
		if (abs >= 1e6) return (v / 1e6).toFixed(2) + 'M ISK';
		if (abs >= 1e3) return (v / 1e3).toFixed(1) + 'K ISK';
		return v.toFixed(0) + ' ISK';
	}

	function formatNum(val, dec = 0) {
		const n = Number(val) || 0;
		return n.toLocaleString('en-US', { minimumFractionDigits: dec, maximumFractionDigits: dec });
	}

	window.afTacticalStudio = function (bootData) {
		if (!bootData) {
			try {
				const el = document.getElementById('af-tactical-boot');
				bootData = el ? JSON.parse(el.textContent || '{}') : {};
			} catch (_) {
				bootData = {};
			}
		}
		const presets = (bootData && bootData.presets) || [];
		const factions = (bootData && bootData.factions) || [];
		const duelOpponents = (bootData && bootData.duel_opponents) || [];
		const waveScenarios = (bootData && bootData.wave_scenarios) || [];
		const initialPVESites = (bootData && bootData.pve_sites) || [];
		const initialSaved = (bootData && bootData.saved_fittings) || [];
		const defaultFit = presets.length > 0 ? JSON.parse(JSON.stringify(presets[0].fit)) : {
			name: 'Omen — Imperial Pulse Cruiser',
			ship_type_id: 2006,
			ship_name: 'Omen',
			hull_class: 'Cruiser',
			faction_theme: 'amarr',
			tag: 'PvE',
			skill_profile: 'all_4',
			target_preset: 'sansha',
			modules: [],
			drones: [],
		};
		const legacySkillMap = { beginner: 'all_3', intermediate: 'all_4', maxed: 'all_5' };
		if (legacySkillMap[defaultFit.skill_profile]) {
			defaultFit.skill_profile = legacySkillMap[defaultFit.skill_profile];
		}

		return {
			lastPresetSkillProfile: (defaultFit.skill_profile && defaultFit.skill_profile !== 'pilot_live') ? defaultFit.skill_profile : 'all_4',
			// Workspace mode: 'wheel' | 'radar' | 'doctrines'
			activeMode: 'wheel',
			// Left drawer tab: 'modules' | 'hulls' | 'saved'
			leftTab: 'modules',
			// Active slot filter for module browser
			activeSlotFilter: 'high',
			ammoTypeFilter: 'all',
			selectedSlot: null, // { kind, index }
			moduleQuery: '',
			moduleResults: [],
			loadingModules: false,

			hullClassFilter: 'all',
			shipQuery: '',
			shipResults: [],
			loadingShips: false,

			presets: presets,
			factions: factions,
			duelOpponents: duelOpponents,
			savedFittings: initialSaved,

			// Phase 3: 1v1 & Fit-vs-Fit Duel Timeline + Auto Tactical Advisor state
			duelOpponentMode: 'preset', // 'preset' | 'saved' | 'eft'
			duelOpponentKey: 'l3_boss',
			duelOpponentSavedID: '',
			duelOpponentFit: null,
			duelOpponentEFT: '',
			duelError: '',
			duelRangeKM: 18,
			duelEnemyWeb: false,
			duelEnemyScram: false,
			duelEnemyNeut: false,
			duelResult: null,
			duelRunning: false,
			duelStale: false,
			duelScrubIdx: 0,

			// Combat Arena Fase 2: Multi-Wave Curated Sites, Custom Builder (Save to DB) & High-Sec CONCORD Gank
			waveTab: 'wave', // 'wave' | 'gank'
			waveMode: 'curated', // 'curated' | 'custom_npc'
			waveScenarios: waveScenarios,
			pveSites: initialPVESites,
			activeSiteKey: 'sansha_refuge',
			activeCustomSiteWaves: null,
			waveScenarioKey: 'hs_anomaly',
			wavePriority: 'ewar_first',
			waveRangeKM: 18,
			waveResult: null,
			waveRunning: false,
			waveStale: false,
			npcFactionFilter: 'all',
			npcSearchQuery: '',
			npcResults: [],
			loadingNPCs: false,
			customWaves: [{ wave_number: 1, label: 'Wave 1', npcs: [] }],
			activeBuilderWaveIdx: 0,
			customSiteName: '',
			savingPVESite: false,
			gankSec: 0.6,
			gankType: 'catalyst',
			gankCount: 3,
			gankResult: null,
			gankRunning: false,
			gankStale: false,

			// Combat Arena Fase 3: Real-Time 60 fps Live Flight & Combat Sandbox state
			liveModalOpen: false,
			liveMode: '1v1', // '1v1' | 'wave'
			liveOpponentSelect: 'preset:l3_boss',
			liveCustomEnemy: null,
			liveLoadingEnemy: false,
			liveBannerText: '',
			liveBannerLife: 0,
			liveRunning: false,
			liveFinished: false,
			liveOutcome: '', // 'VICTORY' | 'DEFEAT' | ''
			liveSpeedMult: 1, // 1x | 2x
			liveCommand: 'orbit_12', // approach | orbit_5 | orbit_12 | orbit_22 | keep_range | burn_away
			livePropOn: true,
			liveRepOn: true,
			liveWebOn: true,
			liveOverheat: false,
			liveHeatPct: 0,
			liveBurnedOut: false,
			liveAnimId: null,
			liveLastTs: 0,
			liveAccumSec: 0,
			liveElapsedSec: 0,
			liveState: null,
			liveBeams: [],
			liveFloaters: [],
			liveTrailPilot: [],
			liveTrailEnemy: [],

			// Phase 4: Embedded Background AI Tactical Audit state
			aiAudit: null,
			aiAuditing: false,

			// Phase 5: D-Scan & Combat Log Autopsy state
			dscanInput: '',
			dscanResult: null,
			dscanError: '',
			dscanRunning: false,
			combatLogInput: '',
			combatLogResult: null,
			combatLogError: '',
			combatLogRunning: false,

			// Batch 3: Fly Today Auto-Downgrade & Combat ROI Payback Bridge
			flyTodayRunning: false,
			roiActivityKey: 'l3_mission',
			roiActivities: [
				{ key: 'l2_mission', label: 'L2 Missions', iskPerHour: 12000000 },
				{ key: 'l3_mission', label: 'L3 Missions', iskPerHour: 28000000 },
				{ key: 'l4_mission', label: 'L4 Missions', iskPerHour: 55000000 },
				{ key: 'ratting',    label: 'Belt / Anom Ratting', iskPerHour: 45000000 },
				{ key: 'abyssal_t2', label: 'Abyssal T2–T3', iskPerHour: 65000000 },
			],

			// Batch 5: Live SSO Pilot Skills, Ammo Picker, Side-by-Side Compare & Fleet Builder
			ssoConnected: !!(bootData && bootData.mode && bootData.mode.sso_connected),
			ssoCharName: (bootData && bootData.mode && bootData.mode.character_name) || '',
			compareModalOpen: false,
			compareKeyA: 'current',
			compareKeyB: presets.length > 0 ? ('preset:' + presets[0].key) : '',
			compareResult: null,
			compareRunning: false,
			compareError: '',
			fleetCounts: {},

			// Aura AI Auto-Fit & Auto-Test Modal state
			autoFitModalOpen: false,
			autoFitSiteKey: 'hs_anomaly',
			autoFitBudgetM: 50,
			autoFitRunning: false,
			autoFitResult: null,
			autoFitError: '',

			fit: defaultFit,
			sim: null,
			simulating: false,
			simError: '',
			toastMsg: '',
			toastTimer: null,

			// Drag & drop + Ghost hover state
			draggingModule: null,
			draggingFromSlot: null, // { kind, index } when reordering fitted slots on the wheel
			dragOverSlotKey: '',
			hoverSlotKey: '',
			hoverModule: null,
			ghostSim: null,
			ghostSlotKey: '',
			ghostTimer: null,
			ghostSeq: 0,

			// Modals
			eftModalOpen: false,
			eftInputText: '',
			eftImporting: false,
			eftError: '',
			infoModalOpen: false,
			infoLoading: false,
			infoError: '',
			infoData: null,
			infoTab: 'attributes',
			infoSourceItem: null,
			traitsExpanded: false,
			savingFit: false,

			// Hologram parallax tilt
			tiltX: 0,
			tiltY: 0,

			// 2D Tactical Radar state
			radarTargetDistKM: 18,
			radarTargetAngle: -0.65,
			radarTargetSpeedMS: 240,
			radarTargetSigM: 125,
			radarDragging: false,
			radarAnimId: null,
			radarPulsePhase: 0,

			init() {
				this.runSimulate();
				this.fetchModules();
				this.fetchShips();
				this.$watch('activeMode', (val) => {
					if (val === 'radar') {
						this.$nextTick(() => {
							this.startRadarLoop();
							if (!this.liveState) this.resetLiveArena();
							else this.drawLiveArenaCanvas();
							if (!this.duelResult || this.duelStale) this.runDuelSim();
							if (!this.waveResult || this.waveStale) this.runWaveSim();
							if (!this.gankResult || this.gankStale) this.runGankSim();
						});
					} else {
						this.stopRadarLoop();
						this.pauseLiveArena();
					}
				});
			},

			notify(msg) {
				this.toastMsg = msg;
				if (this.toastTimer) clearTimeout(this.toastTimer);
				this.toastTimer = setTimeout(() => { this.toastMsg = ''; }, 2800);
			},

			formatISK,
			formatNum,

			factionTheme() {
				const key = (this.sim && this.sim.fit && this.sim.fit.faction_theme) || this.fit.faction_theme || 'amarr';
				return FACTION_PALETTE[key] || FACTION_PALETTE.neutral;
			},

			shipRenderURL(typeID) {
				return 'https://images.evetech.net/types/' + (typeID || 2006) + '/render?size=512';
			},

			itemIconURL(typeID) {
				return 'https://images.evetech.net/types/' + (typeID || 34) + '/icon?size=64';
			},

			handleWheelParallax(e) {
				const rect = e.currentTarget.getBoundingClientRect();
				const nx = ((e.clientX - rect.left) / rect.width - 0.5) * 2;
				const ny = ((e.clientY - rect.top) / rect.height - 0.5) * 2;
				this.tiltY = (nx * 7).toFixed(2);
				this.tiltX = (-ny * 7).toFixed(2);
			},

			resetParallax() {
				this.tiltX = 0;
				this.tiltY = 0;
			},

			async runSimulate() {
				this.simulating = true;
				this.simError = '';
				try {
					const res = await fetch('/tactical/api/simulate', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify(this.fit),
					});
					const data = await res.json();
					if (!res.ok) {
						this.simError = data.error || 'Simulation failed';
						return;
					}
					this.sim = data;
					if (data.fit) {
						this.fit.ship_name = data.fit.ship_name;
						this.fit.hull_class = data.fit.hull_class;
						this.fit.faction_theme = data.fit.faction_theme;
						this.fit.modules = data.fit.modules || [];
						this.fit.drones = data.fit.drones || [];
						this.fit.cargo = data.fit.cargo || [];
					}
					// Keep 1v1 Duel, PvE Wave, and CONCORD Gank synchronized whenever fit/skills/weather/implants change
					if (this.activeMode === 'radar') {
						this.runDuelSim();
						this.runWaveSim();
						this.runGankSim();
					} else {
						this.duelStale = true;
						this.waveStale = true;
						this.gankStale = true;
					}
				} catch (err) {
					this.simError = 'Network error running fitting simulation';
				} finally {
					this.simulating = false;
				}
			},

			async fetchShips() {
				this.loadingShips = true;
				try {
					const params = new URLSearchParams({ class: this.hullClassFilter, q: this.shipQuery });
					const res = await fetch('/tactical/api/ships?' + params.toString());
					const data = await res.json();
					this.shipResults = data.ships || [];
				} catch (_) {
					this.shipResults = [];
				} finally {
					this.loadingShips = false;
				}
			},

			async fetchModules() {
				this.loadingModules = true;
				try {
					const params = new URLSearchParams({ slot: this.activeSlotFilter, q: this.moduleQuery });
					if (this.activeSlotFilter === 'charge' && this.ammoTypeFilter && this.ammoTypeFilter !== 'all') {
						params.set('ammo_type', this.ammoTypeFilter);
					}
					const res = await fetch('/tactical/api/modules?' + params.toString());
					const data = await res.json();
					this.moduleResults = data.modules || [];
				} catch (_) {
					this.moduleResults = [];
				} finally {
					this.loadingModules = false;
				}
			},

			selectShip(ship) {
				this.fit = {
					id: 0,
					name: ship.name + ' Tactical Fit',
					ship_type_id: ship.type_id,
					ship_name: ship.name,
					hull_class: ship.group_name || '',
					faction_theme: '',
					tag: this.fit.tag || 'PvE',
					skill_profile: this.fit.skill_profile || 'intermediate',
					target_preset: this.fit.target_preset || 'guristas',
					modules: [],
					drones: [],
				};
				this.selectedSlot = null;
				this.leftTab = 'modules';
				this.activeSlotFilter = 'high';
				this.fetchModules();
				this.runSimulate();
				this.notify('Loaded hull: ' + ship.name);
			},

			loadPreset(preset) {
				const currentSkill = this.fit.skill_profile;
				this.fit = JSON.parse(JSON.stringify(preset.fit));
				this.fit.skill_profile = currentSkill === 'pilot_live' ? 'pilot_live' : this.normalizeSkillProfile(this.fit.skill_profile);
				if (this.fit.skill_profile !== 'pilot_live') this.lastPresetSkillProfile = this.fit.skill_profile;
				this.selectedSlot = null;
				this.activeMode = 'wheel';
				this.runSimulate();
				this.notify('Loaded doctrine: ' + preset.name);
			},

			loadSavedFitting(rec) {
				if (!rec || !rec.fit) return;
				this.fit = JSON.parse(JSON.stringify(rec.fit));
				this.fit.id = rec.id;
				this.fit.name = rec.name;
				this.fit.skill_profile = this.normalizeSkillProfile(this.fit.skill_profile);
				if (this.fit.skill_profile !== 'pilot_live') this.lastPresetSkillProfile = this.fit.skill_profile;
				this.selectedSlot = null;
				this.activeMode = 'wheel';
				this.runSimulate();
				this.notify('Opened saved fit: ' + rec.name);
			},

			// Radial Slot Calculations (580x580 coordinate space, center 290,290, ring radius 224)
			// Sub-pixel aligned with wheelOuterSVG() and tac-hologram-core (396/580 = 68.28%).
			slotCounts() {
				const s = (this.sim && this.sim.slots) || { high_slots: 5, mid_slots: 4, low_slots: 5, rig_slots: 3 };
				return {
					high: Math.max(0, Math.min(8, s.high_slots || 0)),
					mid:  Math.max(0, Math.min(8, s.mid_slots || 0)),
					low:  Math.max(0, Math.min(8, s.low_slots || 0)),
					rig:  Math.max(0, Math.min(3, s.rig_slots || 0)),
				};
			},

			getModuleAt(kind, index) {
				return (this.fit.modules || []).find((m) => m.slot_kind === kind && m.slot_index === index) || null;
			},

			hoveredWheelSlot() {
				if (!this.hoverSlotKey) return null;
				const parts = this.hoverSlotKey.split('-');
				if (parts.length !== 2) return null;
				const mod = this.getModuleAt(parts[0], Number(parts[1]));
				if (!mod) return null;
				return { kind: parts[0], index: Number(parts[1]), module: mod };
			},

			inferDefaultModuleState(name, groupName, kind) {
				if (this.isPassiveModule({ name, group_name: groupName, slot_kind: kind })) {
					return 'passive';
				}
				return 'active';
			},

			isPassiveModule(mod) {
				if (!mod) return false;
				if (mod.slot_kind === 'rig') return true;
				const low = ((mod.name || '') + ' ' + (mod.group_name || '')).toLowerCase();
				const passiveHints = [
					'extender', 'plate', 'membrane', 'coating', 'damage control',
					'heat sink', 'ballistic control', 'gyrostabilizer', 'magnetic field',
					'drone damage', 'cap recharger', 'capacitor flux', 'capacitor power',
					'co-processor', 'reactor control', 'power diagnostic', 'inertial',
					'nanofiber', 'overdrive', 'expanded cargo', 'tracking enhancer',
					'shield power relay', 'shield flux', 'amplifier', 'rig',
				];
				for (const h of passiveHints) {
					if (low.includes(h)) return true;
				}
				return false;
			},

			inferItemRack(item) {
				if (!item) return this.activeSlotFilter || 'high';
				const nameLow = (item.name || '').toLowerCase();
				const grpLow = (item.group_name || '').toLowerCase();
				const catLow = (item.category || '').toLowerCase();
				const low = nameLow + ' ' + grpLow;

				// 1. Charges / Ammo / Cap Booster Charges / Scripts / Nanite Paste / Probes
				const isCapBoosterCharge = grpLow.includes('capacitor booster charge') || (nameLow.includes('cap booster') && /\b(25|50|75|100|150|200|400|800|3200)\b/.test(nameLow));
				if (
					catLow === 'ammunition' || catLow === 'charge' ||
					isCapBoosterCharge ||
					nameLow.includes('nanite repair paste') ||
					grpLow.includes('script') || nameLow.endsWith(' script') ||
					(nameLow.includes('scanner probe') && !nameLow.includes('launcher')) ||
					(this.activeSlotFilter === 'charge' && catLow !== 'modules' && catLow !== 'module') ||
					low.includes('crystal') ||
					(low.includes('missile') && !low.includes('launcher')) ||
					(low.includes('rocket') && !low.includes('launcher')) ||
					(low.includes('torpedo') && !low.includes('launcher')) ||
					(low.includes('charge') && !low.includes('recharger') && !low.includes('capacitor booster')) ||
					low.includes('ammo') || low.includes('scorch') || low.includes('conflagration') ||
					low.includes('multifrequency') || low.includes('antimatter') || low.includes('void ') ||
					low.includes('null ') || low.includes('phased plasma') || low.includes('emp ') ||
					low.includes('fusion ') || low.includes('barrage')
				) {
					return 'charge';
				}
				if (catLow === 'drones' || catLow === 'drone' || this.activeSlotFilter === 'drone' || (low.includes('drone') && !low.includes('damage') && !low.includes('link') && !low.includes('navigation') && !low.includes('tracking'))) {
					return 'drone';
				}
				if (grpLow.includes('rig') || low.includes('field extender') || low.includes('nano pump') || low.includes('capacitor control circuit') || low.includes('trimark')) {
					return 'rig';
				}
				if (low.includes('launcher') || low.includes('laser') || low.includes('blaster') || low.includes('railgun') || low.includes('autocannon') || low.includes('artillery') || low.includes('turret') || low.includes('cloak') || low.includes('neutralizer') || low.includes('nosferatu') || low.includes('salvager') || low.includes('tractor') || low.includes('mining') || low.includes('probe')) {
					return 'high';
				}
				if (
					(low.includes('shield') && !grpLow.includes('rig') && !low.includes('field extender')) ||
					low.includes('capacitor booster') || low.includes('cap booster') ||
					low.includes('afterburner') || low.includes('microwarpdrive') ||
					low.includes('cap recharger') || low.includes('cap battery') ||
					low.includes('webifier') || low.includes('scrambler') || low.includes('disruptor') ||
					low.includes('tracking computer') || low.includes('omnidirectional tracking') ||
					low.includes('sensor booster') || low.includes('target painter') || low.includes('ecm')
				) {
					return 'mid';
				}
				if ((low.includes('armor') && !grpLow.includes('rig') && !low.includes('nano pump')) || low.includes('damage control') || low.includes('heat sink') || low.includes('ballistic control') || low.includes('gyrostabilizer') || low.includes('magnetic field') || low.includes('drone damage') || low.includes('inertial') || low.includes('nanofiber') || low.includes('overdrive') || low.includes('expanded cargo') || low.includes('co-processor') || low.includes('reactor control') || low.includes('capacitor flux') || low.includes('capacitor power') || low.includes('membrane') || low.includes('plate')) {
					return 'low';
				}
				return this.activeSlotFilter || 'high';
			},

			weaponFamily(name) {
				const low = (name || '').toLowerCase();
				if (low.includes('probe launcher')) return 'probe';
				if (low.includes('capacitor booster') || low.includes('ancillary shield booster')) return 'cap_booster';
				if (low.includes('ancillary armor repairer')) return 'ancillary_armor';
				if (low.includes('tracking computer') || low.includes('omnidirectional tracking')) return 'script_tracking';
				if (low.includes('sensor booster')) return 'script_sensor';
				if (low.includes('laser') || low.includes('pulse') || low.includes('beam')) return 'laser';
				if (low.includes('launcher')) return 'missile';
				if (low.includes('blaster') || low.includes('railgun')) return 'hybrid';
				if (low.includes('autocannon') || low.includes('artillery')) return 'projectile';
				return '';
			},

			chargeFamily(charge) {
				const nameLow = ((charge && charge.name) || '').toLowerCase();
				const grpLow = ((charge && charge.group_name) || '').toLowerCase();
				const low = nameLow + ' ' + grpLow;
				if (grpLow.includes('capacitor booster charge') || (nameLow.includes('cap booster') && /\d/.test(nameLow))) return 'cap_booster';
				if (nameLow.includes('nanite repair paste')) return 'ancillary_armor';
				if (nameLow.includes('tracking speed script') || nameLow.includes('optimal range script')) return 'script_tracking';
				if (nameLow.includes('scan resolution script') || nameLow.includes('targeting range script') || nameLow.includes('eccm script')) return 'script_sensor';
				if (nameLow.includes('scanner probe')) return 'probe';
				if (low.includes('crystal') || low.includes('multifrequency') || low.includes('scorch') || low.includes('conflagration') || low.includes('radio') || low.includes('microwave') || low.includes('ultraviolet') || low.includes('x-ray') || low.includes('gamma') || low.includes('standard')) return 'laser';
				if (low.includes('missile') || low.includes('rocket') || low.includes('torpedo')) return 'missile';
				if (low.includes('hybrid') || low.includes('blaster') || low.includes('railgun') || low.includes('antimatter') || low.includes('void') || low.includes('null') || low.includes('iron') || low.includes('thorium') || low.includes('uranium') || low.includes('plutonium') || low.includes('spike') || low.includes('javelin')) return 'hybrid';
				if (low.includes('projectile') || low.includes('autocannon') || low.includes('artillery') || low.includes('emp') || low.includes('phased plasma') || low.includes('fusion') || low.includes('barrage') || low.includes('hail') || low.includes('tremor') || low.includes('quake') || low.includes('titanium') || low.includes('depleted uranium')) return 'projectile';
				return '';
			},

			turretSizeFromText(text) {
				const low = ' ' + (text || '').toLowerCase() + ' ';
				if (/\bxl\b/.test(low) || low.includes('capital ')) return 'xl';
				if (/\bs\b/.test(low) || low.includes(' small ') || low.includes(' light ') || /\b(75mm|125mm|150mm|200mm autocannon|250mm light|280mm|gatling|dual light)\b/.test(low)) return 's';
				if (/\bm\b/.test(low) || low.includes(' medium ') || /\b(220mm|425mm autocannon|650mm|720mm|heavy pulse|heavy beam|heavy electron|heavy ion|heavy neutron|200mm railgun|250mm railgun|dual 150mm|dual 180mm)\b/.test(low)) return 'm';
				if (/\bl\b/.test(low) || low.includes(' large ') || /\b(350mm|425mm railgun|800mm|1200mm|1400mm|mega |tachyon |ion blaster cannon|neutron blaster cannon|electron blaster cannon)\b/.test(low)) return 'l';
				return '';
			},

			missileSubtypeFromText(text) {
				const low = (text || '').toLowerCase();
				if (low.includes('heavy assault')) return 'ham';
				if (low.includes('rapid light') || low.includes('light missile')) return 'light';
				if (low.includes('rocket')) return 'rocket';
				if (low.includes('rapid heavy') || low.includes('heavy missile')) return 'heavy';
				if (low.includes('cruise')) return 'cruise';
				if (low.includes('torpedo')) return 'torpedo';
				return '';
			},

			isChargeCompatibleWithModule(charge, mod) {
				if (!charge || !mod) return false;
				const wf = this.weaponFamily(mod.name);
				const cf = this.chargeFamily(charge);
				if (wf === '' || wf !== cf) return false;

				// Enforce turret size matching (S/M/L/XL) when both sides specify size
				if (wf === 'laser' || wf === 'hybrid' || wf === 'projectile') {
					const ms = this.turretSizeFromText(mod.name);
					const cs = this.turretSizeFromText(charge.name);
					if (ms && cs && ms !== cs) return false;
				}
				// Enforce missile class matching (Rocket / Light / Heavy / HAM / Cruise / Torpedo)
				if (wf === 'missile') {
					const mm = this.missileSubtypeFromText(mod.name);
					const cm = this.missileSubtypeFromText(charge.name);
					if (mm && cm && mm !== cm) return false;
				}
				return true;
			},

			canDropItemOnSlot(item, slot) {
				if (!item || !slot) return false;
				const rack = this.inferItemRack(item);
				if (rack === 'charge') {
					return !!(slot.module && this.isChargeCompatibleWithModule(item, slot.module));
				}
				return rack === slot.kind;
			},

			validateModuleForSlot(item, targetKind, targetIndex) {
				const rack = this.inferItemRack(item);
				if (rack !== targetKind) {
					return item.name + ' belongs in ' + rack.toUpperCase() + ' slots, not ' + targetKind.toUpperCase();
				}
				const existing = this.getModuleAt(targetKind, targetIndex);
				const low = (item.name || '').toLowerCase();
				const others = (this.fit.modules || []).filter((m) => !(m.slot_kind === targetKind && m.slot_index === targetIndex));

				// Unique module rules (1 Damage Control, 1 Propulsion module)
				if (low.includes('damage control') && others.some((m) => (m.name || '').toLowerCase().includes('damage control'))) {
					return 'Only 1 Damage Control module can be fitted per ship';
				}
				if ((low.includes('afterburner') || low.includes('microwarpdrive')) && others.some((m) => {
					const ml = (m.name || '').toLowerCase();
					return ml.includes('afterburner') || ml.includes('microwarpdrive');
				})) {
					return 'Only 1 Propulsion module (Afterburner or Microwarpdrive) can be fitted';
				}

				// Turret & Launcher hardpoint caps
				if (targetKind === 'high' && this.sim && this.sim.slots) {
					const wf = this.weaponFamily(item.name);
					const prevWf = existing ? this.weaponFamily(existing.name) : '';
					if (wf === 'missile') {
						const used = others.filter((m) => m.slot_kind === 'high' && this.weaponFamily(m.name) === 'missile').length;
						if (this.sim.slots.launcher_slots <= 0) return this.fit.ship_name + ' has 0 Launcher hardpoints';
						if (used >= this.sim.slots.launcher_slots && prevWf !== 'missile') {
							return 'All ' + this.sim.slots.launcher_slots + ' Launcher hardpoints are already used';
						}
					} else if (wf === 'laser' || wf === 'hybrid' || wf === 'projectile') {
						const used = others.filter((m) => {
							const f = this.weaponFamily(m.name);
							return m.slot_kind === 'high' && (f === 'laser' || f === 'hybrid' || f === 'projectile');
						}).length;
						if (this.sim.slots.turret_slots <= 0) return this.fit.ship_name + ' has 0 Turret hardpoints';
						if (used >= this.sim.slots.turret_slots && !(prevWf === 'laser' || prevWf === 'hybrid' || prevWf === 'projectile')) {
							return 'All ' + this.sim.slots.turret_slots + ' Turret hardpoints are already used';
						}
					}
				}
				return '';
			},

			rackCountFitted(kind) {
				return (this.fit.modules || []).filter((m) => m.slot_kind === kind).length;
			},

			unfitRack(kind) {
				const before = (this.fit.modules || []).length;
				this.fit.modules = (this.fit.modules || []).filter((m) => m.slot_kind !== kind);
				if (this.selectedSlot && this.selectedSlot.kind === kind) {
					this.selectedSlot = null;
				}
				if (this.fit.modules.length !== before) {
					this.runSimulate();
					this.notify('Unfitted all ' + kind.toUpperCase() + ' slots');
				}
			},

			radialSlots() {
				const counts = this.slotCounts();
				const cx = 290, cy = 290, r = 224;
				const racks = [
					{ kind: 'high', max: 8, count: counts.high, startDeg: -134, stepDeg: 12.5 },
					{ kind: 'mid',  max: 8, count: counts.mid,  startDeg: -26,  stepDeg: 12.5 },
					{ kind: 'low',  max: 8, count: counts.low,  startDeg: 80,   stepDeg: 12.5 },
					{ kind: 'rig',  max: 3, count: counts.rig,  startDeg: 184,  stepDeg: 13.0 },
				];
				const out = [];
				for (const rk of racks) {
					const span = Math.max(0, rk.count - 1) * rk.stepDeg;
					const quadCenter = rk.startDeg + ((rk.max - 1) * rk.stepDeg) / 2;
					const firstDeg = quadCenter - span / 2;
					for (let i = 0; i < rk.count; i++) {
						const deg = firstDeg + i * rk.stepDeg;
						const pt = polarPoint(cx, cy, r, deg);
						const mod = this.getModuleAt(rk.kind, i);
						out.push({
							key: rk.kind + '-' + i,
							kind: rk.kind,
							index: i,
							available: true,
							x: pt.x,
							y: pt.y,
							pctX: (pt.x / 580) * 100,
							pctY: (pt.y / 580) * 100,
							deg: deg,
							module: mod,
						});
					}
				}
				return out;
			},

			// Outer Segmented Arc Gauges (580x580 space, center 290,290)
			calibrationTicks() {
				const pct = (this.sim && this.sim.calibration && this.sim.calibration.percent) || 0;
				return buildTickSegments(290, 290, 258, 272, 180, 232, 28, pct);
			},

			cpuTicks() {
				const pct = (this.sim && this.sim.cpu && this.sim.cpu.percent) || 0;
				return buildTickSegments(290, 290, 258, 272, 0, 52, 28, pct);
			},

			powergridTicks() {
				const pct = (this.sim && this.sim.powergrid && this.sim.powergrid.percent) || 0;
				return buildTickSegments(290, 290, 258, 272, 58, 112, 28, pct);
			},

			hardpointPips() {
				const s = (this.sim && this.sim.slots) || { turret_slots: 0, launcher_slots: 0 };
				const tUsed = (this.sim && this.sim.turrets_used) || 0;
				const lUsed = (this.sim && this.sim.launchers_used) || 0;
				const pips = [];
				const cx = 290, cy = 290, r = 266;
				let idx = 0;
				for (let i = 0; i < Math.min(8, s.turret_slots || 0); i++) {
					const pt = polarPoint(cx, cy, r, -56 + idx * 4.4);
					pips.push({ x: pt.x.toFixed(1), y: pt.y.toFixed(1), kind: 'turret', used: i < tUsed });
					idx++;
				}
				for (let i = 0; i < Math.min(8, s.launcher_slots || 0); i++) {
					const pt = polarPoint(cx, cy, r, -56 + idx * 4.4);
					pips.push({ x: pt.x.toFixed(1), y: pt.y.toFixed(1), kind: 'launcher', used: i < lUsed });
					idx++;
				}
				return pips;
			},

			// Pure SVG markup (580x580, center 290,290) for orbital bezel, curved-trapezoid slots, segmented gauges, labels, and hardpoint pips.
			wheelOuterSVG() {
				const cx = 290, cy = 290;
				const calOver = !!(this.sim && this.sim.calibration && this.sim.calibration.overloaded);
				const cpuOver = !!(this.sim && this.sim.cpu && this.sim.cpu.overloaded);
				const pgOver  = !!(this.sim && this.sim.powergrid && this.sim.powergrid.overloaded);

				let svg = '';
				// Dark Orbital Bezel Ring & Precision Concentric Track [r=198 .. r=250, center r=224]
				svg += `<circle cx="${cx}" cy="${cy}" r="251" fill="rgba(7, 9, 19, 0.86)" stroke="rgba(148, 163, 184, 0.24)" stroke-width="1.5"></circle>`;
				svg += `<circle cx="${cx}" cy="${cy}" r="224" fill="none" stroke="rgba(15, 23, 42, 0.72)" stroke-width="46"></circle>`;
				svg += `<circle cx="${cx}" cy="${cy}" r="198" fill="none" stroke="rgba(251, 191, 36, 0.34)" stroke-width="1.4"></circle>`;
				svg += `<circle cx="${cx}" cy="${cy}" r="250" fill="none" stroke="rgba(148, 163, 184, 0.16)" stroke-width="1"></circle>`;

				// Outer Gauge Micro-Labels (CAL, CPU, PG, HIGH/MED/LOW/RIG)
				const lbl = (deg, rad, text, color) => {
					const p = polarPoint(cx, cy, rad, deg);
					return `<text x="${p.x.toFixed(1)}" y="${p.y.toFixed(1)}" text-anchor="middle" dominant-baseline="middle" fill="${color}" font-size="8.5" font-family="monospace" font-weight="bold" letter-spacing="1">${text}</text>`;
				};
				svg += calOver ? `<g class="tac-overload-svg">${lbl(238, 276, 'CAL!', '#ff2a55')}</g>` : lbl(238, 276, 'CAL', '#cbd5e1');
				svg += cpuOver ? `<g class="tac-overload-svg">${lbl(-6,  277, 'CPU!', '#ff2a55')}</g>` : lbl(-6,  277, 'CPU', '#38bdf8');
				svg += pgOver  ? `<g class="tac-overload-svg">${lbl(118, 277, 'PG!',  '#ff2a55')}</g>` : lbl(118, 277, 'PG',  '#fb7185');
				svg += lbl(-90, 188, 'HIGH', 'rgba(226,232,240,0.36)');
				svg += lbl(17,  188, 'MID',  'rgba(226,232,240,0.36)');
				svg += lbl(124, 188, 'LOW',  'rgba(226,232,240,0.36)');
				svg += lbl(197, 188, 'RIG',  'rgba(226,232,240,0.36)');

				// Subtle Rack Dividers between High / Mid / Low / Rig
				for (const divDeg of [-36, 70.5, 175.5, 219]) {
					const p1 = polarPoint(cx, cy, 200, divDeg);
					const p2 = polarPoint(cx, cy, 248, divDeg);
					svg += `<line x1="${p1.x.toFixed(1)}" y1="${p1.y.toFixed(1)}" x2="${p2.x.toFixed(1)}" y2="${p2.y.toFixed(1)}" stroke="rgba(251,191,36,0.22)" stroke-width="1" stroke-dasharray="2 3"></line>`;
				}

				// Curved Trapezoid (Annular Sector) Slot Cradles hugging r=202..246
				const halfSpan = 5.45;
				for (const slot of this.radialSlots()) {
					const isSelected = !!(this.selectedSlot && this.selectedSlot.kind === slot.kind && this.selectedSlot.index === slot.index);
					const isDrop = this.dragOverSlotKey === slot.key;
					const isHover = this.hoverSlotKey === slot.key;
					const isGhost = this.ghostSlotKey === slot.key;
					const d = annularSectorPath(cx, cy, 202, 246, slot.deg - halfSpan, slot.deg + halfSpan);

					let fill = 'rgba(3, 5, 12, 0.92)';
					let stroke = 'none';
					let strokeW = '0';

					if (slot.module) {
						fill = slot.module.state === 'offline' ? 'rgba(6, 9, 20, 0.65)' : 'rgba(15, 23, 42, 0.92)';
						if (slot.module.state === 'active') {
							stroke = 'rgba(74, 222, 128, 0.72)';
							strokeW = '1';
						} else if (slot.module.state === 'overheated') {
							stroke = 'rgba(251, 113, 133, 0.90)';
							strokeW = '1.2';
						} else if (slot.module.state === 'passive') {
							stroke = 'rgba(148, 163, 184, 0.32)';
							strokeW = '0.9';
						}
					} else if (isHover) {
						fill = 'rgba(20, 28, 48, 0.92)';
					}

					if (isGhost) {
						stroke = '#38bdf8';
						strokeW = '1.4';
						fill = 'rgba(14, 165, 233, 0.25)';
					}
					if (this.draggingModule && this.canDropItemOnSlot(this.draggingModule, slot)) {
						stroke = 'rgba(251, 191, 36, 0.65)';
						strokeW = '1.1';
					}
					if (isDrop || isSelected) {
						const dropOk = !this.draggingModule || this.canDropItemOnSlot(this.draggingModule, slot);
						stroke = dropOk ? '#fbbf24' : '#f43f5e';
						strokeW = '1.5';
						fill = dropOk ? 'rgba(30, 27, 75, 0.88)' : 'rgba(136, 19, 55, 0.55)';
					}

					svg += `<path d="${d}" fill="${fill}" stroke="${stroke}" stroke-width="${strokeW}" stroke-linejoin="round"></path>`;

					// Outer accent arc on fitted active/overheated trapezoids
					if (slot.module && (slot.module.state === 'active' || slot.module.state === 'overheated')) {
						const pA = polarPoint(cx, cy, 247.5, slot.deg - halfSpan + 0.8);
						const pB = polarPoint(cx, cy, 247.5, slot.deg + halfSpan - 0.8);
						const arcColor = slot.module.state === 'overheated' ? '#fb7185' : '#4ade80';
						svg += `<path d="M ${pA.x.toFixed(2)} ${pA.y.toFixed(2)} A 247.5 247.5 0 0 1 ${pB.x.toFixed(2)} ${pB.y.toFixed(2)}" fill="none" stroke="${arcColor}" stroke-width="2" stroke-linecap="round"></path>`;
					}
				}

				// Calibration Segmented Arc (Left — Silver/White, animated crimson pulse when overloaded)
				svg += calOver ? `<g class="tac-overload-svg">` : `<g>`;
				for (const seg of this.calibrationTicks()) {
					const stroke = seg.active ? (calOver ? '#ff2a55' : '#e2e8f0') : 'rgba(148,163,184,0.20)';
					svg += `<line x1="${seg.x1}" y1="${seg.y1}" x2="${seg.x2}" y2="${seg.y2}" stroke="${stroke}" stroke-width="2.6" stroke-linecap="round"></line>`;
				}
				svg += `</g>`;
				// CPU Segmented Arc (Right-Mid — Ice Blue #38bdf8 + Amber Ghost Preview ticks, animated pulse when overloaded)
				const cpuGhostPct = (this.ghostSim && this.ghostSim.cpu && this.ghostSim.cpu.percent) || 0;
				const cpuBaseTicks = this.cpuTicks();
				const cpuGhostTicks = buildTickSegments(cx, cy, 258, 272, 0, 52, 28, cpuGhostPct);
				svg += cpuOver ? `<g class="tac-overload-svg">` : `<g>`;
				for (let i = 0; i < cpuBaseTicks.length; i++) {
					const seg = cpuBaseTicks[i];
					const gActive = this.ghostSim && cpuGhostTicks[i] && cpuGhostTicks[i].active;
					let stroke = 'rgba(56,189,248,0.18)';
					if (seg.active) stroke = cpuOver ? '#ff2a55' : '#38bdf8';
					else if (gActive) stroke = (this.ghostSim.cpu.overloaded ? '#f43f5e' : '#fbbf24');
					svg += `<line x1="${seg.x1}" y1="${seg.y1}" x2="${seg.x2}" y2="${seg.y2}" stroke="${stroke}" stroke-width="2.8" stroke-linecap="round"></line>`;
				}
				svg += `</g>`;
				// Powergrid Segmented Arc (Bottom-Right — Crimson Coral #fb7185 + Amber Ghost Preview ticks, animated pulse when overloaded)
				const pgGhostPct = (this.ghostSim && this.ghostSim.powergrid && this.ghostSim.powergrid.percent) || 0;
				const pgBaseTicks = this.powergridTicks();
				const pgGhostTicks = buildTickSegments(cx, cy, 258, 272, 58, 112, 28, pgGhostPct);
				svg += pgOver ? `<g class="tac-overload-svg">` : `<g>`;
				for (let i = 0; i < pgBaseTicks.length; i++) {
					const seg = pgBaseTicks[i];
					const gActive = this.ghostSim && pgGhostTicks[i] && pgGhostTicks[i].active;
					let stroke = 'rgba(244,63,94,0.20)';
					if (seg.active) stroke = pgOver ? '#ff2a55' : '#fb7185';
					else if (gActive) stroke = (this.ghostSim.powergrid.overloaded ? '#ff2a55' : '#fbbf24');
					svg += `<line x1="${seg.x1}" y1="${seg.y1}" x2="${seg.x2}" y2="${seg.y2}" stroke="${stroke}" stroke-width="2.8" stroke-linecap="round"></line>`;
				}
				svg += `</g>`;
				// Hardpoint Pips (Top-Right Collar)
				for (const pip of this.hardpointPips()) {
					const fill = pip.used ? (pip.kind === 'turret' ? '#fde68a' : '#38bdf8') : 'rgba(148,163,184,0.24)';
					const stroke = pip.used ? '#ffffff' : 'rgba(148,163,184,0.50)';
					svg += `<circle cx="${pip.x}" cy="${pip.y}" r="4.2" fill="${fill}" stroke="${stroke}" stroke-width="1.1"></circle>`;
				}
				return svg;
			},

			clickSlot(slot) {
				if (this.selectedSlot && this.selectedSlot.kind === slot.kind && this.selectedSlot.index === slot.index) {
					this.selectedSlot = null;
					return;
				}
				this.selectedSlot = { kind: slot.kind, index: slot.index };
				this.leftTab = 'modules';
				if (this.activeSlotFilter !== slot.kind) {
					this.activeSlotFilter = slot.kind;
					this.moduleQuery = '';
					this.fetchModules();
				}
			},

			equipModuleToSlot(item, targetKind, targetIndex) {
				if (!item || !item.type_id) return;
				const inferredRack = this.inferItemRack(item);

				// Ammo / Charge loading from the Ammo tab (supports High weapons, Mid Cap/Ancillary Boosters/EWAR scripts, Low Ancillary Armor Repairer)
				if (inferredRack === 'charge' || targetKind === 'charge') {
					let loaded = 0;
					if (typeof targetIndex === 'number' && targetKind && targetKind !== 'charge') {
						const targetMod = this.getModuleAt(targetKind, targetIndex);
						if (!targetMod || !this.isChargeCompatibleWithModule(item, targetMod)) {
							this.notify(item.name + ' is not compatible with ' + (targetMod ? targetMod.name : 'that slot'));
							return;
						}
						targetMod.charge_type_id = item.type_id;
						targetMod.charge_name = item.name;
						loaded = 1;
					} else {
						for (const m of (this.fit.modules || [])) {
							if (this.isChargeCompatibleWithModule(item, m)) {
								m.charge_type_id = item.type_id;
								m.charge_name = item.name;
								loaded++;
							}
						}
					}
					if (loaded === 0) {
						this.notify('No compatible fitted module found for ' + item.name);
						return;
					}
					this.runSimulate();
					this.notify('Loaded ' + item.name + ' into ' + loaded + ' compatible module' + (loaded > 1 ? 's' : ''));
					return;
				}

				if (inferredRack === 'drone' || targetKind === 'drone') {
					const existing = (this.fit.drones || []).find((d) => d.type_id === item.type_id);
					if (existing) {
						existing.quantity += 1;
					} else {
						this.fit.drones = [...(this.fit.drones || []), { type_id: item.type_id, name: item.name, quantity: 5, active: true }];
					}
					this.runSimulate();
					this.notify('Added drone: ' + item.name);
					return;
				}

				const kind = targetKind || (this.selectedSlot && this.selectedSlot.kind) || inferredRack || 'high';
				const maxCount = this.slotCounts()[kind] || 0;
				if (maxCount <= 0) {
					this.notify('This hull has no ' + kind + ' slots');
					return;
				}

				let idx = typeof targetIndex === 'number' ? targetIndex : -1;
				if (idx < 0 && this.selectedSlot && this.selectedSlot.kind === kind) {
					idx = this.selectedSlot.index;
				}
				if (idx < 0) {
					for (let i = 0; i < maxCount; i++) {
						if (!this.getModuleAt(kind, i)) {
							idx = i;
							break;
						}
					}
				}
				if (idx < 0) {
					this.notify('All ' + kind.toUpperCase() + ' slots are full — click a slot to replace it');
					return;
				}

				const errMsg = this.validateModuleForSlot(item, kind, idx);
				if (errMsg) {
					this.notify(errMsg);
					return;
				}

				const nextMods = (this.fit.modules || []).filter((m) => !(m.slot_kind === kind && m.slot_index === idx));
				nextMods.push({
					slot_kind: kind,
					slot_index: idx,
					type_id: item.type_id,
					name: item.name,
					group_name: item.group_name || '',
					state: this.inferDefaultModuleState(item.name, item.group_name, kind),
				});
				this.fit.modules = nextMods;
				this.selectedSlot = null;
				this.runSimulate();
				this.notify('Fitted ' + item.name);
			},

			setModuleState(kind, index, newState) {
				const m = this.getModuleAt(kind, index);
				if (!m) return;
				if (this.isPassiveModule(m) && newState !== 'passive' && newState !== 'offline') {
					newState = 'passive';
				}
				m.state = newState;
				this.runSimulate();
			},

			cycleModuleState(kind, index) {
				const m = this.getModuleAt(kind, index);
				if (!m) return;
				if (this.isPassiveModule(m)) {
					m.state = (m.state === 'offline') ? 'passive' : 'offline';
					this.runSimulate();
					return;
				}
				const order = ['active', 'overheated', 'offline'];
				const next = order[(order.indexOf(m.state) + 1) % order.length];
				m.state = next;
				this.runSimulate();
			},

			removeModule(kind, index) {
				this.fit.modules = (this.fit.modules || []).filter((m) => !(m.slot_kind === kind && m.slot_index === index));
				this.selectedSlot = null;
				this.runSimulate();
			},

			toggleDrone(idx) {
				if (!this.fit.drones || !this.fit.drones[idx]) return;
				this.fit.drones[idx].active = !this.fit.drones[idx].active;
				this.runSimulate();
			},

			removeDrone(idx) {
				this.fit.drones.splice(idx, 1);
				this.runSimulate();
			},

			attachIconDragGhost(e, slotKind, typeID) {
				if (!e || !e.dataTransfer || typeof e.dataTransfer.setDragImage !== 'function') return;

				const palettes = {
					high:   { border: '#fb7185', glow: 'rgba(244, 63, 94, 0.48)',  ring: 'rgba(251, 113, 133, 0.8)' },
					mid:    { border: '#38bdf8', glow: 'rgba(56, 189, 248, 0.48)', ring: 'rgba(56, 189, 248, 0.8)' },
					low:    { border: '#fbbf24', glow: 'rgba(251, 191, 36, 0.48)', ring: 'rgba(251, 191, 36, 0.8)' },
					rig:    { border: '#a78bfa', glow: 'rgba(167, 139, 250, 0.48)', ring: 'rgba(167, 139, 250, 0.8)' },
					drone:  { border: '#34d399', glow: 'rgba(52, 211, 153, 0.48)', ring: 'rgba(52, 211, 153, 0.8)' },
					charge: { border: '#f59e0b', glow: 'rgba(245, 158, 11, 0.48)', ring: 'rgba(251, 191, 36, 0.85)' }
				};
				const pal = palettes[(slotKind || '').toLowerCase()] || palettes.low;

				const srcImg = e.currentTarget && typeof e.currentTarget.querySelector === 'function'
					? e.currentTarget.querySelector('img')
					: null;

				const size = 64;
				const cx = size / 2;
				const cy = size / 2;
				const canvas = document.createElement('canvas');
				canvas.width = size;
				canvas.height = size;
				canvas.style.cssText = 'position:fixed;left:0;top:0;width:64px;height:64px;pointer-events:none;z-index:-1;';

				const ctx = canvas.getContext('2d');
				if (!ctx) return;

				const roundRectPath = (x, y, w, h, r) => {
					ctx.beginPath();
					ctx.moveTo(x + r, y);
					ctx.lineTo(x + w - r, y);
					ctx.quadraticCurveTo(x + w, y, x + w, y + r);
					ctx.lineTo(x + w, y + h - r);
					ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h);
					ctx.lineTo(x + r, y + h);
					ctx.quadraticCurveTo(x, y + h, x, y + h - r);
					ctx.lineTo(x, y + r);
					ctx.quadraticCurveTo(x, y, x + r, y);
					ctx.closePath();
				};

				// 1. Soft radial orbital aura glow
				const aura = ctx.createRadialGradient(cx, cy, 12, cx, cy, 31);
				aura.addColorStop(0, pal.glow);
				aura.addColorStop(1, 'rgba(0, 0, 0, 0)');
				ctx.fillStyle = aura;
				ctx.fillRect(0, 0, size, size);

				// 2. Dashed orbital targeting ring
				ctx.save();
				ctx.strokeStyle = pal.ring;
				ctx.lineWidth = 1.25;
				ctx.setLineDash([6, 4]);
				ctx.beginPath();
				ctx.arc(cx, cy, 27.5, 0, Math.PI * 2);
				ctx.stroke();
				ctx.restore();

				// 3. Cardinal tactical reticle ticks (N/S/E/W)
				ctx.save();
				ctx.strokeStyle = pal.border;
				ctx.lineWidth = 1.6;
				ctx.lineCap = 'round';
				ctx.beginPath();
				ctx.moveTo(cx, 1.5); ctx.lineTo(cx, 6);
				ctx.moveTo(cx, size - 6); ctx.lineTo(cx, size - 1.5);
				ctx.moveTo(1.5, cy); ctx.lineTo(6, cy);
				ctx.moveTo(size - 6, cy); ctx.lineTo(size - 1.5, cy);
				ctx.stroke();
				ctx.restore();

				// 4. Deep orbital glass squircle container
				const boxX = 10, boxY = 10, boxS = 44, boxR = 11;
				const bgGrad = ctx.createRadialGradient(22, 18, 2, cx, cy, 30);
				bgGrad.addColorStop(0, 'rgba(30, 41, 59, 0.96)');
				bgGrad.addColorStop(1, 'rgba(9, 13, 28, 0.98)');
				roundRectPath(boxX, boxY, boxS, boxS, boxR);
				ctx.fillStyle = bgGrad;
				ctx.fill();

				// 5. Synchronous blit of the already-decoded module icon
				ctx.save();
				roundRectPath(boxX + 2, boxY + 2, boxS - 4, boxS - 4, boxR - 2);
				ctx.clip();
				if (srcImg && srcImg.complete && srcImg.naturalWidth > 0) {
					ctx.drawImage(srcImg, 13, 13, 38, 38);
				} else {
					// Geometric fallback if icon is still loading
					ctx.strokeStyle = pal.border;
					ctx.lineWidth = 1.5;
					ctx.beginPath();
					ctx.moveTo(cx, 20);
					ctx.lineTo(44, cy);
					ctx.lineTo(cx, 44);
					ctx.lineTo(20, cy);
					ctx.closePath();
					ctx.stroke();
				}
				ctx.restore();

				// 6. Top inner glass highlight + crisp slot-colored border
				ctx.save();
				roundRectPath(boxX + 0.75, boxY + 0.75, boxS - 1.5, boxS - 1.5, boxR - 0.5);
				ctx.strokeStyle = pal.border;
				ctx.lineWidth = 1.5;
				ctx.stroke();
				ctx.beginPath();
				ctx.moveTo(boxX + boxR, boxY + 1.5);
				ctx.lineTo(boxX + boxS - boxR, boxY + 1.5);
				ctx.strokeStyle = 'rgba(255, 255, 255, 0.28)';
				ctx.lineWidth = 1;
				ctx.stroke();
				ctx.restore();

				document.body.appendChild(canvas);
				e.dataTransfer.setDragImage(canvas, cx, cy);

				requestAnimationFrame(() => {
					setTimeout(() => {
						if (canvas.parentNode) canvas.parentNode.removeChild(canvas);
					}, 0);
				});
			},

			onDragStartModule(item, e) {
				this.draggingModule = item;
				this.draggingFromSlot = null;
				if (e && e.dataTransfer) {
					e.dataTransfer.effectAllowed = 'copy';
					e.dataTransfer.setData('text/plain', String(item.type_id));
					this.attachIconDragGhost(e, item.slot_kind || this.activeSlotFilter, item.type_id);
				}
			},

			onDragStartFittedSlot(slot, e) {
				if (!slot || !slot.module) return;
				this.draggingFromSlot = { kind: slot.kind, index: slot.index };
				this.draggingModule = null;
				if (e && e.dataTransfer) {
					e.dataTransfer.effectAllowed = 'move';
					e.dataTransfer.setData('text/plain', slot.key);
					this.attachIconDragGhost(e, slot.kind, slot.module.type_id);
				}
			},

			onDropOnSlot(slot) {
				this.dragOverSlotKey = '';
				if (this.draggingFromSlot) {
					const src = this.draggingFromSlot;
					this.draggingFromSlot = null;
					if (src.kind !== slot.kind || src.index === slot.index) {
						if (src.kind !== slot.kind) this.notify('Modules can only be moved within the same rack (' + src.kind.toUpperCase() + ')');
						return;
					}
					const modA = this.getModuleAt(src.kind, src.index);
					const modB = this.getModuleAt(slot.kind, slot.index);
					if (modA) modA.slot_index = slot.index;
					if (modB) modB.slot_index = src.index;
					this.selectedSlot = { kind: slot.kind, index: slot.index };
					return;
				}
				if (!this.draggingModule) return;
				this.equipModuleToSlot(this.draggingModule, slot.kind, slot.index);
				this.draggingModule = null;
			},

			stripAllModules() {
				this.fit.modules = [];
				this.selectedSlot = null;
				this.runSimulate();
				this.notify('Stripped all modules from hull');
			},

			normalizeSkillProfile(prof) {
				const map = { beginner: 'all_3', intermediate: 'all_4', maxed: 'all_5' };
				if (!prof) return 'all_4';
				return map[prof] || prof;
			},

			setSkillProfile(prof) {
				const normalized = this.normalizeSkillProfile(prof);
				if (normalized !== 'pilot_live') {
					this.lastPresetSkillProfile = normalized;
				}
				this.fit.skill_profile = normalized;
				this.runSimulate();
			},

			setTargetFaction(key) {
				this.fit.target_preset = key;
				this.runSimulate();
			},

			async importEFT() {
				if (!this.eftInputText.trim()) return;
				this.eftImporting = true;
				this.eftError = '';
				try {
					const res = await fetch('/tactical/api/import-eft', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({
							eft: this.eftInputText,
							skill_profile: this.fit.skill_profile,
							target_preset: this.fit.target_preset,
						}),
					});
					const data = await res.json();
					if (!res.ok) {
						this.eftError = data.error || 'Failed to parse EFT block';
						return;
					}
					this.sim = data;
					this.fit = data.fit;
					this.eftModalOpen = false;
					this.eftInputText = '';
					this.notify('Imported EFT: ' + this.fit.name);
				} catch (_) {
					this.eftError = 'Network error importing EFT';
				} finally {
					this.eftImporting = false;
				}
			},

			async saveFitting() {
				this.savingFit = true;
				try {
					const res = await fetch('/tactical/api/fittings', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify(this.fit),
					});
					const rec = await res.json();
					if (!res.ok) {
						this.notify(rec.error || 'Failed to save fit');
						return;
					}
					this.fit.id = rec.id;
					const idx = this.savedFittings.findIndex((f) => f.id === rec.id);
					if (idx >= 0) this.savedFittings.splice(idx, 1, rec);
					else this.savedFittings.unshift(rec);
					this.notify('Saved fit to Doctrine Library!');
				} catch (_) {
					this.notify('Network error saving fit');
				} finally {
					this.savingFit = false;
				}
			},

			async deleteSavedFitting(id) {
				try {
					const res = await fetch('/tactical/api/fittings/' + id, { method: 'DELETE' });
					if (res.ok) {
						this.savedFittings = this.savedFittings.filter((f) => f.id !== id);
						if (this.fit.id === id) this.fit.id = 0;
						this.notify('Deleted saved fit');
					}
				} catch (_) {}
			},

			copyToClipboard(text, label) {
				if (!text) return;
				navigator.clipboard.writeText(text).then(() => {
					this.notify('Copied ' + label + ' to clipboard');
				});
			},

			// =================================================================
			// Interactive 2D Tactical Range & Orbit Radar Sandbox (HTML5 Canvas)
			// Synchronized 1:1 with backend CCP EVE Online Combat Arena formulas
			// =================================================================
			ccpTurretHitChance(distKM, optKM, fallKM, trackingScore, angularRadS, targetSigM) {
				const tr = trackingScore > 0 ? trackingScore : 35.0;
				const sig = Math.max(targetSigM || 125, 15.0);
				const trackTerm = (angularRadS * 40000.0) / (tr * sig);
				const rangeTerm = distKM > optKM ? (distKM - optKM) / Math.max(fallKM, 0.5) : 0.0;
				return Math.pow(0.5, trackTerm * trackTerm + rangeTerm * rangeTerm);
			},

			ccpTurretAvgDamageMult(p) {
				if (p <= 0) return 0;
				const clamped = Math.min(1.0, p);
				if (clamped <= 0.01) return 3.0 * clamped;
				return 0.03 + (clamped - 0.01) * ((clamped + 0.99) / 2.0);
			},

			ccpMissileApplication(targetSigM, targetSpeedMS, expRadiusM, expVelMS, drf) {
				const eRad = expRadiusM > 0 ? expRadiusM : 140.0;
				const eVel = expVelMS > 0 ? expVelMS : 100.0;
				const factor = drf > 0 ? drf : 0.682;
				const sigRatio = Math.max(targetSigM || 125, 15.0) / eRad;
				let app = Math.min(1.0, sigRatio);
				if (targetSpeedMS > 1.0) {
					const velTerm = Math.pow(sigRatio * (eVel / targetSpeedMS), factor);
					if (velTerm < app) app = velTerm;
				}
				return Math.max(0, Math.min(1.0, app));
			},

			radarAppliedDPS() {
				if (!this.sim || !this.sim.offense) return { dps: 0, hitPct: 0, ttk: '—', outOfLock: false };
				const off = this.sim.offense;
				const d = this.radarTargetDistKM;
				const maxLock = (this.sim.targeting && this.sim.targeting.max_targeting_range_km) || 0;
				if (maxLock > 0 && d > maxLock) {
					return { dps: 0, hitPct: 0, ttk: 'LOCK!', outOfLock: true };
				}
				const sig = Math.max(this.radarTargetSigM || 125, 15);
				let effSpeed = Math.max(this.radarTargetSpeedMS || 0, 0);

				// Apply pilot's own fitted Stasis Webifier when target is inside web optimal range
				if (off.has_pilot_web && off.pilot_web_factor > 0) {
					const webRange = off.pilot_web_range_km > 0 ? off.pilot_web_range_km : 10;
					if (d <= webRange) {
						effSpeed *= (1.0 - off.pilot_web_factor);
					}
				}

				// 1. Turrets (official CCP hit-chance + wrecking shot average multiplier)
				let turretApp = 0;
				if ((off.turret_dps || 0) > 0) {
					const opt = Math.max(off.optimal_range_km || 1, 1);
					const fall = Math.max(off.falloff_range_km || 0.5, 0.5);
					const angular = effSpeed / Math.max(d * 1000, 1000);
					const hitP = this.ccpTurretHitChance(d, opt, fall, off.turret_tracking, angular, sig);
					turretApp = off.turret_dps * this.ccpTurretAvgDamageMult(hitP);
				}

				// 2. Missiles (actual flight range + CCP explosion radius/velocity/DRF)
				let missileApp = 0;
				if ((off.missile_dps || 0) > 0) {
					const mRange = off.missile_range_km > 0 ? off.missile_range_km : Math.max(off.optimal_range_km || 28, 28);
					if (d <= mRange) {
						missileApp = off.missile_dps * this.ccpMissileApplication(sig, effSpeed, off.missile_exp_radius_m, off.missile_exp_vel_ms, off.missile_drf);
					}
				}

				// 3. Drones (official Drone Control Range + close-orbit drone tracking)
				let droneApp = 0;
				if ((off.drone_dps || 0) > 0) {
					const dRange = off.drone_range_km > 0 ? off.drone_range_km : 45;
					if (d <= dRange) {
						const droneHit = this.ccpTurretHitChance(1.5, 2.5, 2.5, 85.0, effSpeed / 1500.0, sig);
						droneApp = off.drone_dps * this.ccpTurretAvgDamageMult(droneHit);
					}
				}

				const total = Math.round((turretApp + missileApp + droneApp) * 10) / 10;
				const maxBase = Math.max(off.total_dps || 1, 1);
				const hitPct = Math.min(100, Math.round((total / maxBase) * 100));
				const activeOp = (this.duelOpponents || []).find((o) => o.key === this.duelOpponentKey);
				const targetEHP = (activeOp && activeOp.total_ehp) || 18000;
				const ttk = total > 1 ? Math.round(targetEHP / total) + 's' : '∞';
				return { dps: total, hitPct, ttk };
			},

			startRadarLoop() {
				this.stopRadarLoop();
				const step = () => {
					this.radarPulsePhase = (this.radarPulsePhase + 0.015) % 1;
					this.drawRadarCanvas();
					this.radarAnimId = requestAnimationFrame(step);
				};
				this.radarAnimId = requestAnimationFrame(step);
			},

			stopRadarLoop() {
				if (this.radarAnimId) {
					cancelAnimationFrame(this.radarAnimId);
					this.radarAnimId = null;
				}
			},

			handleRadarPointer(e, isDown) {
				const canvas = this.$refs.radarCanvas;
				if (!canvas) return;
				if (isDown) this.radarDragging = true;
				if (!this.radarDragging) return;
				const rect = canvas.getBoundingClientRect();
				const cx = rect.width / 2;
				const cy = rect.height / 2;
				const dx = e.clientX - rect.left - cx;
				const dy = e.clientY - rect.top - cy;
				const maxRadiusPx = Math.min(cx, cy) - 24;
				const distPx = Math.sqrt(dx * dx + dy * dy);
				this.radarTargetDistKM = Math.max(1, Math.min(60, Math.round((distPx / maxRadiusPx) * 60)));
				this.radarTargetAngle = Math.atan2(dy, dx);
			},

			drawRadarCanvas() {
				const canvas = this.$refs.radarCanvas;
				if (!canvas) return;
				const dpr = window.devicePixelRatio || 1;
				const w = canvas.clientWidth || 540;
				const h = canvas.clientHeight || 420;
				if (canvas.width !== Math.floor(w * dpr) || canvas.height !== Math.floor(h * dpr)) {
					canvas.width = Math.floor(w * dpr);
					canvas.height = Math.floor(h * dpr);
				}
				const ctx = canvas.getContext('2d');
				ctx.save();
				ctx.scale(dpr, dpr);
				ctx.clearRect(0, 0, w, h);

				const cx = w / 2;
				const cy = h / 2;
				const maxR = Math.min(cx, cy) - 24;
				const kmToPx = (km) => (Math.min(km, 60) / 60) * maxR;

				// Deep space tactical grid
				ctx.strokeStyle = 'rgba(139, 92, 246, 0.14)';
				ctx.lineWidth = 1;
				[15, 30, 45, 60].forEach((km) => {
					const r = kmToPx(km);
					ctx.beginPath();
					ctx.arc(cx, cy, r, 0, Math.PI * 2);
					ctx.stroke();
					ctx.fillStyle = 'rgba(148, 163, 184, 0.55)';
					ctx.font = '10px monospace';
					ctx.fillText(km + ' km', cx + 4, cy - r + 11);
				});

				// Crosshair axes
				ctx.beginPath();
				ctx.moveTo(cx - maxR, cy); ctx.lineTo(cx + maxR, cy);
				ctx.moveTo(cx, cy - maxR); ctx.lineTo(cx, cy + maxR);
				ctx.stroke();

				// Animated radar sweep pulse
				ctx.beginPath();
				ctx.arc(cx, cy, this.radarPulsePhase * maxR, 0, Math.PI * 2);
				ctx.strokeStyle = 'rgba(56, 189, 248, ' + (0.28 * (1 - this.radarPulsePhase)).toFixed(2) + ')';
				ctx.lineWidth = 1.5;
				ctx.stroke();

				// EWAR Tactical Rings: Scram 9km, Web 10km, Disruptor 24km
				const drawRing = (km, color, dash, label) => {
					const r = kmToPx(km);
					ctx.save();
					ctx.setLineDash(dash);
					ctx.strokeStyle = color;
					ctx.lineWidth = 1.6;
					ctx.beginPath();
					ctx.arc(cx, cy, r, 0, Math.PI * 2);
					ctx.stroke();
					ctx.fillStyle = color;
					ctx.font = 'bold 9.5px monospace';
					ctx.fillText(label, cx + r * 0.72, cy + r * 0.72);
					ctx.restore();
				};

				const off = (this.sim && this.sim.offense) || {};
				const optKM = off.optimal_range_km || 0;
				const fallKM = off.falloff_range_km || 0;
				const missileKM = off.missile_range_km || 0;
				const droneKM = off.drone_range_km || 0;

				drawRing(9, 'rgba(244, 63, 94, 0.55)', [3, 3], 'SCRAM 9km');
				drawRing(24, 'rgba(251, 191, 36, 0.45)', [5, 4], 'POINT 24km');

				if (off.has_pilot_web && (off.pilot_web_range_km || 0) > 0) {
					drawRing(off.pilot_web_range_km, 'rgba(251, 146, 60, 0.72)', [2, 3], 'WEB ' + off.pilot_web_range_km + 'km');
				}
				if ((off.turret_dps || 0) > 0 && optKM > 0) {
					drawRing(optKM, 'rgba(52, 211, 153, 0.85)', [], 'OPTIMAL ' + optKM + 'km');
					if (fallKM > 0) {
						const totalFall = Math.round((optKM + fallKM) * 10) / 10;
						drawRing(totalFall, 'rgba(56, 189, 248, 0.60)', [6, 4], 'FALLOFF ' + totalFall + 'km');
					}
				}
				if ((off.missile_dps || 0) > 0 && missileKM > 0) {
					drawRing(missileKM, 'rgba(16, 185, 129, 0.85)', [], 'MISSILE ' + missileKM + 'km');
				}
				if ((off.drone_dps || 0) > 0 && droneKM > 0) {
					drawRing(droneKM, 'rgba(167, 139, 250, 0.70)', [4, 4], 'DRONE ' + droneKM + 'km');
				}

				// Pilot ship center beacon
				ctx.fillStyle = '#fbbf24';
				ctx.beginPath();
				ctx.arc(cx, cy, 6, 0, Math.PI * 2);
				ctx.fill();
				ctx.strokeStyle = 'rgba(251, 191, 36, 0.45)';
				ctx.lineWidth = 5;
				ctx.stroke();

				// Draggable Enemy Target Blip
				const tR = kmToPx(this.radarTargetDistKM);
				const tx = cx + Math.cos(this.radarTargetAngle) * tR;
				const ty = cy + Math.sin(this.radarTargetAngle) * tR;

				// Engagement line
				ctx.strokeStyle = 'rgba(244, 63, 94, 0.75)';
				ctx.lineWidth = 1.5;
				ctx.setLineDash([4, 3]);
				ctx.beginPath();
				ctx.moveTo(cx, cy);
				ctx.lineTo(tx, ty);
				ctx.stroke();
				ctx.setLineDash([]);

				// Orbit tangent vector arrow
				const tanAngle = this.radarTargetAngle + Math.PI / 2;
				const arrowLen = 18 + Math.min(34, this.radarTargetSpeedMS / 25);
				const ax = tx + Math.cos(tanAngle) * arrowLen;
				const ay = ty + Math.sin(tanAngle) * arrowLen;
				ctx.strokeStyle = '#38bdf8';
				ctx.lineWidth = 2;
				ctx.beginPath();
				ctx.moveTo(tx, ty);
				ctx.lineTo(ax, ay);
				ctx.stroke();

				// Enemy reticle
				ctx.fillStyle = '#f43f5e';
				ctx.beginPath();
				ctx.arc(tx, ty, 8, 0, Math.PI * 2);
				ctx.fill();
				ctx.strokeStyle = '#fecdd3';
				ctx.lineWidth = 2;
				ctx.stroke();

				ctx.fillStyle = '#ffffff';
				ctx.font = 'bold 11px monospace';
				ctx.fillText('TARGET • ' + this.radarTargetDistKM + ' km', tx + 13, ty - 6);

				ctx.restore();
			},

			// =================================================================
			// Phase 3: 1v1 Duel & Boss Combat Timeline Simulator + SVG Chart
			// =================================================================
			selectDuelSavedFit(sf) {
				if (!sf || !sf.fit) return;
				this.duelOpponentMode = 'saved';
				this.duelOpponentSavedID = 'saved-' + sf.id;
				this.duelOpponentFit = JSON.parse(JSON.stringify(sf.fit));
				this.runDuelSim();
			},

			selectDuelDoctrineFit(pr) {
				if (!pr || !pr.fit) return;
				this.duelOpponentMode = 'saved';
				this.duelOpponentSavedID = 'doc-' + pr.key;
				this.duelOpponentFit = JSON.parse(JSON.stringify(pr.fit));
				this.runDuelSim();
			},

			async runDuelSim() {
				this.duelRunning = true;
				this.duelStale = false;
				this.duelError = '';
				try {
					const payload = {
						fit: this.fit,
						opponent_key: this.duelOpponentKey,
						range_km: Number(this.duelRangeKM) || 18,
						enemy_web: this.duelEnemyWeb,
						enemy_scram: this.duelEnemyScram,
						enemy_neut: this.duelEnemyNeut,
						include_sweep: true,
					};
					if (this.duelOpponentMode === 'saved' && this.duelOpponentFit) {
						payload.opponent_fit = this.duelOpponentFit;
					} else if (this.duelOpponentMode === 'eft' && this.duelOpponentEFT.trim()) {
						payload.opponent_eft = this.duelOpponentEFT.trim();
					}
					const res = await fetch('/tactical/api/duel', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify(payload),
					});
					const data = await res.json();
					if (!res.ok) {
						this.duelError = data.error || 'Duel simulation failed';
						return;
					}
					this.duelResult = data;
					this.duelScrubIdx = Math.max(0, (data.points || []).length - 1);
					if (!this.liveRunning && this.liveElapsedSec === 0) {
						this.resetLiveArena();
					}
				} catch (_) {
					this.duelError = 'Network error running duel simulation';
				} finally {
					this.duelRunning = false;
				}
			},

			async fetchNPCs() {
				this.loadingNPCs = true;
				try {
					const params = new URLSearchParams({
						faction: this.npcFactionFilter === 'all' ? '' : this.npcFactionFilter,
						q: this.npcSearchQuery || '',
					});
					const res = await fetch('/tactical/api/npcs?' + params.toString());
					const data = await res.json();
					this.npcResults = (data && data.npcs) || [];
				} catch (_) {
					this.npcResults = [];
				} finally {
					this.loadingNPCs = false;
				}
			},

			selectPVESite(site) {
				if (!site) return;
				this.waveMode = 'curated';
				this.activeSiteKey = site.key;
				this.waveRangeKM = site.default_range_km || 18;
				if (site.is_built_in) {
					this.activeCustomSiteWaves = null;
				} else {
					this.activeCustomSiteWaves = site.waves || [];
				}
				this.runWaveSim();
			},

			addBuilderWave() {
				if (this.customWaves.length >= 5) return;
				const num = this.customWaves.length + 1;
				this.customWaves.push({ wave_number: num, label: 'Wave ' + num, npcs: [] });
				this.activeBuilderWaveIdx = this.customWaves.length - 1;
			},

			removeBuilderWave(idx) {
				if (this.customWaves.length <= 1) return;
				this.customWaves.splice(idx, 1);
				this.customWaves.forEach((w, i) => {
					w.wave_number = i + 1;
					w.label = 'Wave ' + (i + 1);
				});
				this.activeBuilderWaveIdx = Math.min(this.activeBuilderWaveIdx, this.customWaves.length - 1);
				this.runWaveSim();
			},

			addCustomWaveNPC(npc) {
				if (!npc || !npc.type_id) return;
				const wave = this.customWaves[this.activeBuilderWaveIdx] || this.customWaves[0];
				if (!wave) return;
				const existing = wave.npcs.find((x) => x.type_id === npc.type_id);
				if (existing) {
					existing.count = Math.min(20, existing.count + 1);
				} else {
					wave.npcs.push({
						type_id: npc.type_id,
						name: npc.name,
						faction: npc.faction || '',
						class: npc.class || '',
						count: 1,
					});
				}
				this.waveMode = 'custom_npc';
				this.runWaveSim();
			},

			adjustCustomWaveNPC(idx, delta) {
				const wave = this.customWaves[this.activeBuilderWaveIdx] || this.customWaves[0];
				if (!wave || !wave.npcs[idx]) return;
				wave.npcs[idx].count += delta;
				if (wave.npcs[idx].count <= 0) {
					wave.npcs.splice(idx, 1);
				} else if (wave.npcs[idx].count > 20) {
					wave.npcs[idx].count = 20;
				}
				if (this.customWaves.some((w) => w.npcs.length > 0)) {
					this.runWaveSim();
				}
			},

			async saveCustomPVESite() {
				const name = (this.customSiteName || '').trim();
				const nonEmptyWaves = this.customWaves.filter((w) => w.npcs && w.npcs.length > 0);
				if (!name) {
					this.notify('Enter a Site Name before saving');
					return;
				}
				if (nonEmptyWaves.length === 0) {
					this.notify('Add at least one NPC to save a custom site');
					return;
				}
				this.savingPVESite = true;
				try {
					const res = await fetch('/tactical/api/pve-sites', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({
							name: name,
							faction: (nonEmptyWaves[0].npcs[0] && nonEmptyWaves[0].npcs[0].faction) || 'Custom',
							category: 'Custom',
							default_range_km: Number(this.waveRangeKM) || 18,
							waves: nonEmptyWaves.map((w, i) => ({
								wave_number: i + 1,
								label: 'Wave ' + (i + 1),
								npcs: w.npcs.map((n) => ({ type_id: n.type_id, name: n.name, count: n.count })),
							})),
						}),
					});
					const data = await res.json();
					if (!res.ok) {
						this.notify(data.error || 'Failed to save custom site');
						return;
					}
					if (data && data.site) {
						this.pveSites.push(data.site);
						this.customSiteName = '';
						this.selectPVESite(data.site);
						this.notify('Saved custom site "' + data.site.name + '" to database');
					}
				} catch (_) {
					this.notify('Network error saving custom site');
				} finally {
					this.savingPVESite = false;
				}
			},

			async deleteCustomPVESite(site) {
				if (!site || !site.id) return;
				try {
					const res = await fetch('/tactical/api/pve-sites/' + site.id, { method: 'DELETE' });
					if (res.ok) {
						this.pveSites = this.pveSites.filter((s) => s.id !== site.id);
						if (this.activeSiteKey === site.key) {
							this.activeSiteKey = 'sansha_refuge';
							this.activeCustomSiteWaves = null;
							this.runWaveSim();
						}
						this.notify('Deleted custom site');
					}
				} catch (_) {}
			},

			async runWaveSim() {
				this.waveRunning = true;
				this.waveStale = false;
				try {
					const payload = {
						fit: this.fit,
						scenario_key: this.waveScenarioKey,
						priority: this.wavePriority,
						range_km: Number(this.waveRangeKM) || 18,
					};
					if (this.waveMode === 'custom_npc') {
						const nonEmpty = this.customWaves.filter((w) => w.npcs && w.npcs.length > 0);
						if (nonEmpty.length > 0) {
							payload.custom_waves = nonEmpty.map((w, i) => ({
								wave_number: i + 1,
								label: 'Wave ' + (i + 1),
								npcs: w.npcs.map((x) => ({ type_id: x.type_id, name: x.name, count: x.count })),
							}));
						} else {
							payload.site_key = this.activeSiteKey || 'sansha_refuge';
						}
					} else if (this.activeCustomSiteWaves && this.activeCustomSiteWaves.length > 0) {
						payload.custom_waves = this.activeCustomSiteWaves;
					} else {
						payload.site_key = this.activeSiteKey || 'sansha_refuge';
					}
					const res = await fetch('/tactical/api/wave', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify(payload),
					});
					const data = await res.json();
					if (res.ok) this.waveResult = data;
				} catch (_) {
				} finally {
					this.waveRunning = false;
				}
			},

			async runGankSim() {
				this.gankRunning = true;
				this.gankStale = false;
				try {
					const res = await fetch('/tactical/api/gank', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({
							fit: this.fit,
							security_status: Number(this.gankSec) || 0.6,
							ganker_type: this.gankType,
							ganker_count: Number(this.gankCount) || 3,
						}),
					});
					const data = await res.json();
					if (res.ok) this.gankResult = data;
				} catch (_) {
				} finally {
					this.gankRunning = false;
				}
			},

			waveTimelineSVG() {
				if (!this.waveResult || !this.waveResult.points || this.waveResult.points.length < 2) return '';
				const pts = this.waveResult.points;
				const W = 560, H = 148, padL = 34, padR = 14, padT = 12, padB = 20;
				const innerW = W - padL - padR;
				const innerH = H - padT - padB;
				const maxT = Math.max(pts[pts.length - 1].second || 1, 1);
				const maxEnemies = Math.max(this.waveResult.total_enemies || 1, 1);
				const xOf = (s) => padL + (s / maxT) * innerW;
				const yPct = (p) => padT + (1 - Math.max(0, Math.min(100, p)) / 100) * innerH;

				let svg = '';
				for (const g of [0, 50, 100]) {
					const y = yPct(g);
					svg += `<line x1="${padL}" y1="${y.toFixed(1)}" x2="${W - padR}" y2="${y.toFixed(1)}" stroke="rgba(148,163,184,0.15)" stroke-width="1"/>`;
					svg += `<text x="${padL - 5}" y="${(y + 3).toFixed(1)}" text-anchor="end" fill="#94a3b8" font-size="8.5" font-family="monospace">${g}%</text>`;
				}
				const poly = (fn) => pts.map((p) => `${xOf(p.second).toFixed(1)},${yPct(fn(p)).toFixed(1)}`).join(' ');
				svg += `<polyline fill="none" stroke="#f59e0b" stroke-width="1.4" stroke-dasharray="4 3" points="${poly((p) => p.pilot_cap_pct)}"/>`;
				svg += `<polyline fill="none" stroke="#fb7185" stroke-width="1.8" points="${poly((p) => (p.enemies_alive / maxEnemies) * 100)}"/>`;
				svg += `<polyline fill="none" stroke="#34d399" stroke-width="2.2" points="${poly((p) => p.pilot_hp_pct)}"/>`;
				svg += `<text x="${padL}" y="${H - 4}" fill="#94a3b8" font-size="8.5" font-family="monospace">0s</text>`;
				svg += `<text x="${W - padR}" y="${H - 4}" text-anchor="end" fill="#94a3b8" font-size="8.5" font-family="monospace">${maxT}s</text>`;
				return svg;
			},

			// =================================================================
			// Combat Arena Fase 3: Real-Time 60 fps Live Flight & Combat Sandbox
			// =================================================================
			openLiveArenaModal(autoStart = false) {
				this.liveMode = '1v1';
				this.liveModalOpen = true;
				if (!this.npcResults || this.npcResults.length === 0) {
					this.fetchNPCs();
				}
				if (this.duelOpponentMode === 'preset') {
					this.liveOpponentSelect = 'preset:' + (this.duelOpponentKey || 'l3_boss');
					this.liveCustomEnemy = null;
				}
				this.resetLiveArena();
				this.$nextTick(() => {
					requestAnimationFrame(() => {
						this.drawLiveArenaCanvas();
						if (autoStart) this.toggleLiveArena();
					});
				});
			},

			async openLiveWaveModal() {
				if (!this.waveResult || !this.waveResult.resolved_waves || this.waveResult.resolved_waves.length === 0) {
					await this.runWaveSim();
				}
				this.liveMode = 'wave';
				this.liveModalOpen = true;
				this.resetLiveArena();
				this.$nextTick(() => {
					requestAnimationFrame(() => {
						this.drawLiveArenaCanvas();
						this.toggleLiveArena();
					});
				});
			},

			spawnWaveEnemies(specs, waveNum) {
				const list = [];
				let seq = 1;
				const total = specs.reduce((a, b) => a + Math.max(1, b.count || 1), 0);
				for (const sp of specs) {
					const cnt = Math.max(1, sp.count || 1);
					for (let i = 1; i <= cnt; i++) {
						const angle = ((seq - 1) / Math.max(1, total)) * Math.PI * 1.4 - Math.PI * 0.7;
						const distM = Math.max(10000, Math.min(26000, (sp.optimal_km || 18) * 950));
						list.push({
							id: 'w' + waveNum + '-' + seq,
							name: cnt > 1 ? (sp.name + ' #' + i) : sp.name,
							cls: sp.class || 'Cruiser',
							x: Math.cos(angle) * distM,
							y: Math.sin(angle) * distM,
							vx: 0,
							vy: 0,
							heading: angle + Math.PI,
							maxHP: Math.max(sp.ehp || 5000, 300),
							hp: Math.max(sp.ehp || 5000, 300),
							dps: sp.dps || 80,
							activeTank: 0,
							optKM: sp.optimal_km || 16,
							fallKM: sp.falloff_km || 8,
							tracking: sp.tracking_score || 40,
							speedMS: sp.speed_ms || 260,
							sigM: sp.sig_radius_m || 120,
							hasWeb: !!sp.has_web,
							hasScram: !!sp.has_scram,
							neutGJs: sp.neut_gjs || 0,
							dmgProfile: sp.damage_profile || { em: 0.25, thermal: 0.35, kinetic: 0.25, explosive: 0.15 },
							alive: true,
							trail: [],
						});
						seq++;
					}
				}
				return list;
			},

			getLivePrimaryEnemy() {
				const st = this.liveState;
				if (!st || !st.enemies || st.enemies.length === 0) return null;
				let t = st.enemies.find((e) => e.id === st.targetId && e.alive);
				if (!t) {
					t = st.enemies.find((e) => e.alive) || st.enemies[0];
					if (t) st.targetId = t.id;
				}
				st.enemy = t;
				return t;
			},

			lockLiveEnemy(id) {
				if (!this.liveState || !this.liveState.enemies) return;
				const found = this.liveState.enemies.find((e) => e.id === id && e.alive);
				if (found) {
					this.liveState.targetId = found.id;
					this.liveState.enemy = found;
					this.drawLiveArenaCanvas();
				}
			},

			handleLiveCanvasClick(ev) {
				const canvas = this.$refs.liveArenaCanvas;
				const st = this.liveState;
				if (!canvas || !st || !st.enemies) return;
				const rect = canvas.getBoundingClientRect();
				const clickX = ev.clientX - rect.left;
				const clickY = ev.clientY - rect.top;
				const w = canvas.clientWidth || 560;
				const h = canvas.clientHeight || 340;
				const cx = w / 2, cy = h / 2;
				const pxPerM = st.lastPxPerM || ((Math.min(w, h) * 0.44) / 20000);

				let best = null, bestD = 30;
				for (const e of st.enemies) {
					if (!e.alive) continue;
					const ex = cx + e.x * pxPerM;
					const ey = cy + e.y * pxPerM;
					const d = Math.hypot(clickX - ex, clickY - ey);
					if (d < bestD) {
						bestD = d;
						best = e;
					}
				}
				if (best) {
					this.lockLiveEnemy(best.id);
				}
			},

			async selectLiveOpponent(val) {
				if (!val) return;
				this.liveOpponentSelect = val;
				this.pauseLiveArena();

				if (val.startsWith('preset:')) {
					this.duelOpponentMode = 'preset';
					this.duelOpponentKey = val.slice(7);
					this.duelResult = null;
					this.liveCustomEnemy = null;
					this.resetLiveArena();
					return;
				}

				this.liveLoadingEnemy = true;
				try {
					if (val.startsWith('saved:') || val.startsWith('doc:')) {
						let targetFit = null;
						if (val.startsWith('saved:')) {
							const id = Number(val.slice(6));
							const sf = (this.savedFittings || []).find((x) => x.id === id);
							if (sf && sf.fit) targetFit = sf.fit;
						} else {
							const key = val.slice(4);
							const pr = (this.presets || []).find((x) => x.key === key);
							if (pr && pr.fit) targetFit = pr.fit;
						}
						if (targetFit) {
							const res = await fetch('/tactical/api/duel', {
								method: 'POST',
								headers: { 'Content-Type': 'application/json' },
								body: JSON.stringify({
									fit: this.fit,
									opponent_fit: targetFit,
									range_km: Number(this.duelRangeKM) || 18,
									enemy_web: this.duelEnemyWeb,
									enemy_scram: this.duelEnemyScram,
									enemy_neut: this.duelEnemyNeut,
								}),
							});
							const data = await res.json();
							if (res.ok && data && data.opponent) {
								this.liveCustomEnemy = data.opponent;
							}
						}
					} else if (val.startsWith('npc:')) {
						const tid = Number(val.slice(4));
						const npc = (this.npcResults || []).find((x) => x.type_id === tid);
						const res = await fetch('/tactical/api/wave', {
							method: 'POST',
							headers: { 'Content-Type': 'application/json' },
							body: JSON.stringify({
								fit: this.fit,
								range_km: Number(this.duelRangeKM) || 18,
								custom_npcs: [{ type_id: tid, name: (npc && npc.name) || ('NPC #' + tid), count: 1 }],
							}),
						});
						const data = await res.json();
						const eSpec = data && data.scenario && data.scenario.enemies && data.scenario.enemies[0];
						if (res.ok && eSpec) {
							this.liveCustomEnemy = {
								name: eSpec.name,
								total_ehp: eSpec.ehp,
								dps: eSpec.dps,
								active_tank_ehps: 0,
								optimal_km: eSpec.optimal_km,
								falloff_km: eSpec.falloff_km,
								tracking_score: eSpec.tracking_score,
								speed_ms: eSpec.speed_ms,
								sig_radius_m: eSpec.sig_radius_m,
								neut_gjs: eSpec.neut_gjs,
								damage_profile: eSpec.damage_profile,
							};
							this.duelEnemyWeb = !!eSpec.has_web;
							this.duelEnemyScram = !!eSpec.has_scram;
							this.duelEnemyNeut = (eSpec.neut_gjs || 0) > 0;
						}
					}
				} catch (_) {
				} finally {
					this.liveLoadingEnemy = false;
					this.resetLiveArena();
				}
			},

			closeLiveArenaModal() {
				this.pauseLiveArena();
				this.liveModalOpen = false;
			},

			resetLiveArena() {
				this.pauseLiveArena();
				const s = this.sim;
				const maxS = (s && s.shield && s.shield.raw_hp) || 2000;
				const maxA = (s && s.armor && s.armor.raw_hp) || 2500;
				const maxH = (s && s.structure && s.structure.raw_hp) || 1800;
				const maxCap = (s && s.capacitor && s.capacitor.capacity_gj) || 1200;

				this.liveRunning = false;
				this.liveFinished = false;
				this.liveOutcome = '';
				this.liveElapsedSec = 0;
				this.liveAccumSec = 0;
				this.liveHeatPct = 0;
				this.liveBurnedOut = false;
				this.liveBannerText = '';
				this.liveBannerLife = 0;
				this.liveBeams = [];
				this.liveFloaters = [];
				this.liveTrailPilot = [];
				this.liveTrailEnemy = [];

				let enemies = [];
				let waveQueue = [];
				let totalWaves = 1;
				let siteName = '';
				let bountyISK = 0;
				let pilotStartX = -9000;

				if (this.liveMode === 'wave' && this.waveResult && this.waveResult.resolved_waves && this.waveResult.resolved_waves.length > 0) {
					const rw = this.waveResult.resolved_waves;
					enemies = this.spawnWaveEnemies(rw[0], 1);
					waveQueue = rw.slice(1);
					totalWaves = rw.length;
					siteName = (this.waveResult.scenario && this.waveResult.scenario.name) || 'Multi-Wave Site';
					bountyISK = this.waveResult.est_reward_isk || 0;
					pilotStartX = -11000;
				} else {
					const activeOp = this.liveCustomEnemy
						|| (this.duelResult && this.duelResult.opponent)
						|| (this.duelOpponents || []).find((o) => o.key === this.duelOpponentKey)
						|| { name: 'L3 Pirate Cruiser Boss', total_ehp: 24000, dps: 210, active_tank_ehps: 45, optimal_km: 20, falloff_km: 10, tracking_score: 32, speed_ms: 240, sig_radius_m: 140, neut_gjs: 0 };
					const startDistM = Math.max(8000, Math.min(35000, (Number(this.duelRangeKM) || 18) * 1000));
					pilotStartX = -startDistM * 0.45;
					enemies = [{
						id: 'e1',
						name: activeOp.name || 'Hostile Cruiser',
						cls: 'Cruiser',
						x: startDistM * 0.55,
						y: 0,
						vx: 0,
						vy: 0,
						heading: Math.PI,
						maxHP: Math.max(activeOp.total_ehp || 20000, 1000),
						hp: Math.max(activeOp.total_ehp || 20000, 1000),
						dps: activeOp.dps || 210,
						activeTank: activeOp.active_tank_ehps || 40,
						optKM: activeOp.optimal_km || 18,
						fallKM: activeOp.falloff_km || 10,
						tracking: activeOp.tracking_score || 35,
						speedMS: activeOp.speed_ms || 250,
						sigM: activeOp.sig_radius_m || 135,
						hasWeb: false,
						hasScram: false,
						neutGJs: activeOp.neut_gjs || 0,
						dmgProfile: activeOp.damage_profile || { em: 0.25, thermal: 0.35, kinetic: 0.25, explosive: 0.15 },
						alive: true,
						trail: [],
					}];
				}

				const primary = enemies[0];
				const initDistM = primary ? Math.hypot(primary.x - pilotStartX, primary.y) : 18000;

				const liveMods = ((s && s.live_modules) || []).map((m) => ({
					...m,
					active: !!m.starts_active,
					charges: m.uses_charges ? (m.max_charges || 8) : 0,
					cycleAccum: 0,
					stopReason: '',
				}));

				this.liveState = {
					pilot: {
						x: pilotStartX,
						y: 0,
						vx: 0,
						vy: 0,
						heading: 0,
						maxShield: maxS, shield: maxS,
						maxArmor: maxA, armor: maxA,
						maxHull: maxH, hull: maxH,
						maxCap: maxCap, cap: maxCap,
					},
					modules: liveMods,
					cappedOut: false,
					enemy: primary,
					enemies: enemies,
					targetId: primary ? primary.id : '',
					waveNum: 1,
					totalWaves: totalWaves,
					waveQueue: waveQueue,
					siteName: siteName,
					bountyISK: bountyISK,
					distKM: Math.round(initDistM / 100) / 10,
					transversalMS: 0,
					angularRadS: 0,
					pilotAppliedDPS: 0,
					pilotExpectedDPS: 0,
					pilotHitPct: 100,
					pilotFireStatus: 'OK',
					pilotDmgHistory: [],
					enemyAppliedDPS: 0,
					scrammedNow: false,
					lastPxPerM: 0.01,
				};
				this.$nextTick(() => this.drawLiveArenaCanvas());
			},

			toggleLiveModule(id) {
				const st = this.liveState;
				if (!st || !Array.isArray(st.modules)) return;
				const m = st.modules.find((x) => x.id === id);
				if (!m) return;
				if (m.active) {
					m.active = false;
					m.stopReason = '';
					return;
				}
				if (m.uses_charges && m.charges <= 0) {
					m.stopReason = 'EMPTY';
					this.liveFloaters.push({ x: st.pilot.x, y: st.pilot.y, text: 'NO CHARGES!', color: '#f59e0b', life: 1.1, dy: 0 });
					return;
				}
				if (m.category === 'prop_mwd' && st.scrammedNow) {
					m.stopReason = 'SCRAM';
					this.liveFloaters.push({ x: st.pilot.x, y: st.pilot.y, text: 'MWD SCRAMMED!', color: '#fb7185', life: 1.1, dy: 0 });
					return;
				}
				if ((m.cap_need_gj || 0) > 0 && st.pilot.cap < m.cap_need_gj) {
					m.stopReason = 'CAP';
					this.liveFloaters.push({ x: st.pilot.x, y: st.pilot.y, text: 'LOW CAPACITOR!', color: '#fb7185', life: 1.1, dy: 0 });
					return;
				}
				m.active = true;
				m.stopReason = '';
				m.cycleAccum = 0;
			},

			computeLiveResists(baseRes, modules, category, bonKey) {
				const base = baseRes || { em: 0, thermal: 0, kinetic: 0, explosive: 0 };
				const res = [
					1 - (base.em || 0) / 100,
					1 - (base.thermal || 0) / 100,
					1 - (base.kinetic || 0) / 100,
					1 - (base.explosive || 0) / 100,
				];
				const modsPerType = [[], [], [], []];
				for (const m of (modules || [])) {
					if (!m.active || m.category !== category) continue;
					const b = m[bonKey];
					if (!Array.isArray(b)) continue;
					for (let i = 0; i < 4; i++) {
						if ((b[i] || 0) > 0) modsPerType[i].push(b[i]);
					}
				}
				for (let i = 0; i < 4; i++) {
					if (modsPerType[i].length === 0) continue;
					modsPerType[i].sort((a, b) => b - a);
					for (let k = 0; k < modsPerType[i].length; k++) {
						const pen = Math.exp(-Math.pow(k / 2.67, 2));
						res[i] *= (1 - modsPerType[i][k] * pen);
					}
					res[i] = Math.max(0.05, Math.min(1.0, res[i]));
				}
				return {
					em: (1 - res[0]) * 100,
					thermal: (1 - res[1]) * 100,
					kinetic: (1 - res[2]) * 100,
					explosive: (1 - res[3]) * 100,
				};
			},

			toggleLiveArena() {
				if (!this.liveState || this.liveFinished) {
					this.resetLiveArena();
				}
				if (this.liveRunning) {
					this.pauseLiveArena();
					return;
				}
				this.liveRunning = true;
				this.liveLastTs = performance.now();
				const loop = (ts) => {
					if (!this.liveRunning) return;
					const rawDt = Math.min(0.05, Math.max(0.001, (ts - this.liveLastTs) / 1000));
					this.liveLastTs = ts;
					const dt = rawDt * (Number(this.liveSpeedMult) || 1);
					this.stepLivePhysics(dt);
					this.drawLiveArenaCanvas();
					if (this.liveRunning) {
						this.liveAnimId = requestAnimationFrame(loop);
					}
				};
				this.liveAnimId = requestAnimationFrame(loop);
			},

			pauseLiveArena() {
				this.liveRunning = false;
				if (this.liveAnimId) {
					cancelAnimationFrame(this.liveAnimId);
					this.liveAnimId = null;
				}
			},

			setLiveCommand(cmd) {
				this.liveCommand = cmd;
			},

			liveLayerDmgMult(layer, prof) {
				if (!layer || !layer.resists) return 0.55;
				const r = layer.resists;
				const p = prof || { em: 0.25, thermal: 0.25, kinetic: 0.25, explosive: 0.25 };
				const m = (p.em || 0) * (1 - (r.em || 0) / 100)
					+ (p.thermal || 0) * (1 - (r.thermal || 0) / 100)
					+ (p.kinetic || 0) * (1 - (r.kinetic || 0) / 100)
					+ (p.explosive || 0) * (1 - (r.explosive || 0) / 100);
				return Math.max(0.05, m);
			},

			stepLivePhysics(dt) {
				const st = this.liveState;
				if (!st || this.liveFinished) return;
				const s = this.sim;
				const nav = (s && s.navigation) || {};
				const off = (s && s.offense) || {};
				const p = st.pilot;
				const target = this.getLivePrimaryEnemy();
				if (!target) return;

				if (this.liveBannerLife > 0) {
					this.liveBannerLife = Math.max(0, this.liveBannerLife - dt);
				}

				const dx = target.x - p.x;
				const dy = target.y - p.y;
				const distM = Math.max(500, Math.hypot(dx, dy));
				const ux = dx / distM;
				const uy = dy / distM;
				const tx = -uy;
				const ty = ux;

				// Check live EWAR from ALL surviving enemies + manual checkboxes
				let anyScram = this.duelEnemyScram && distM <= 9500;
				let anyWeb = this.duelEnemyWeb && distM <= 11000;
				for (const en of st.enemies) {
					if (!en.alive) continue;
					const ed = Math.hypot(en.x - p.x, en.y - p.y);
					if (en.hasScram && ed <= 10000) anyScram = true;
					if (en.hasWeb && ed <= 12000) anyWeb = true;
				}
				const scrammed = anyScram && nav.has_active_mwd;
				st.scrammedNow = scrammed;

				// Auto-stop any active MWD module when warp-scrambled
				const mods = st.modules || [];
				if (anyScram) {
					for (const m of mods) {
						if (m.category === 'prop_mwd' && m.active) {
							m.active = false;
							m.stopReason = 'SCRAM';
						}
					}
				}
				const hasActiveMWDMod = mods.some((m) => m.category === 'prop_mwd' && m.active);
				const hasActiveABMod = mods.some((m) => m.category === 'prop_ab' && m.active);
				const hasAnyPropMod = mods.some((m) => m.category === 'prop_mwd' || m.category === 'prop_ab');
				let pilotMaxSpd = nav.scrammed_velocity_ms || Math.max(180, (nav.max_velocity_ms || 450) * 0.35);
				if (hasActiveMWDMod) {
					pilotMaxSpd = nav.max_velocity_ms || 450;
				} else if (hasActiveABMod) {
					pilotMaxSpd = nav.has_active_mwd ? (nav.scrammed_velocity_ms || 350) : (nav.max_velocity_ms || 450);
				} else if (!hasAnyPropMod) {
					pilotMaxSpd = nav.max_velocity_ms || 300;
				}
				if (anyWeb) pilotMaxSpd *= 0.40;

				// Desired velocity vector for pilot relative to locked primary target
				let desiredPx = 0, desiredPy = 0;
				const orbitDesired = (targetR) => {
					const radialErr = (distM - targetR) / Math.max(targetR, 2000);
					const radialMix = Math.max(-0.85, Math.min(0.85, radialErr * 1.4));
					const vx = ux * radialMix + tx * (1 - Math.abs(radialMix) * 0.45);
					const vy = uy * radialMix + ty * (1 - Math.abs(radialMix) * 0.45);
					const norm = Math.hypot(vx, vy) || 1;
					return [vx / norm * pilotMaxSpd, vy / norm * pilotMaxSpd];
				};
				switch (this.liveCommand) {
					case 'approach':
						desiredPx = ux * pilotMaxSpd;
						desiredPy = uy * pilotMaxSpd;
						break;
					case 'orbit_5':
						[desiredPx, desiredPy] = orbitDesired(5000);
						break;
					case 'orbit_12':
						[desiredPx, desiredPy] = orbitDesired(12000);
						break;
					case 'orbit_22':
						[desiredPx, desiredPy] = orbitDesired(22000);
						break;
					case 'keep_range': {
						const prefR = Math.max(4000, ((off.optimal_range_km || 14) * 0.85) * 1000);
						if (distM > prefR + 1200) { desiredPx = ux * pilotMaxSpd; desiredPy = uy * pilotMaxSpd; }
						else if (distM < prefR - 1200) { desiredPx = -ux * pilotMaxSpd; desiredPy = -uy * pilotMaxSpd; }
						break;
					}
					case 'burn_away':
						desiredPx = -ux * pilotMaxSpd;
						desiredPy = -uy * pilotMaxSpd;
						break;
				}

				const alignTau = Math.max(1.2, (nav.align_time_seconds || 4.5) * 0.45);
				const lerpP = Math.min(1, dt / alignTau);
				p.vx += (desiredPx - p.vx) * lerpP;
				p.vy += (desiredPy - p.vy) * lerpP;
				p.x += p.vx * dt;
				p.y += p.vy * dt;
				if (Math.hypot(p.vx, p.vy) > 5) p.heading = Math.atan2(p.vy, p.vx);

				// Update every alive enemy ship independently
				const activeWebMod = (st.modules || []).find((m) => m.category === 'web' && m.active);
				const webRangeM = ((activeWebMod && activeWebMod.web_range_km) || off.pilot_web_range_km || 10) * 1000;
				const webFactor = (activeWebMod && activeWebMod.web_factor) || off.pilot_web_factor || 0.55;
				let sumX = p.x, sumY = p.y, bodyCount = 1;
				for (let idx = 0; idx < st.enemies.length; idx++) {
					const e = st.enemies[idx];
					if (!e.alive) continue;
					const edx = e.x - p.x;
					const edy = e.y - p.y;
					const edist = Math.max(500, Math.hypot(edx, edy));
					const eux = edx / edist;
					const euy = edy / edist;
					const etx = -euy;
					const ety = eux;

					let enemyMaxSpd = e.speedMS || 250;
					if (e.id === target.id && activeWebMod && edist <= webRangeM) {
						enemyMaxSpd *= (1 - webFactor);
					}
					const ePrefM = Math.max(3500, e.optKM * 880);
					const eErr = (edist - ePrefM) / Math.max(ePrefM, 2500);
					const eRad = Math.max(-0.85, Math.min(0.85, eErr * 1.3));
					const orbitSign = idx % 2 === 0 ? -1 : 1;
					const eDirX = (-eux) * eRad + (etx * orbitSign) * (1 - Math.abs(eRad) * 0.4);
					const eDirY = (-euy) * eRad + (ety * orbitSign) * (1 - Math.abs(eRad) * 0.4);
					const eNorm = Math.hypot(eDirX, eDirY) || 1;
					const lerpE = Math.min(1, dt / 2.2);
					e.vx += ((eDirX / eNorm) * enemyMaxSpd - e.vx) * lerpE;
					e.vy += ((eDirY / eNorm) * enemyMaxSpd - e.vy) * lerpE;
					e.x += e.vx * dt;
					e.y += e.vy * dt;
					if (Math.hypot(e.vx, e.vy) > 5) e.heading = Math.atan2(e.vy, e.vx);

					sumX += e.x; sumY += e.y; bodyCount++;
				}

				// Softly recenter camera around battlefield centroid
				const midX = sumX / bodyCount;
				const midY = sumY / bodyCount;
				p.x -= midX; p.y -= midY;
				for (const e of st.enemies) {
					e.x -= midX; e.y -= midY;
					if (e.alive) {
						e.trail.push({ x: e.x, y: e.y });
						if (e.trail.length > 28) e.trail.shift();
					}
				}
				this.liveTrailPilot.push({ x: p.x, y: p.y });
				if (this.liveTrailPilot.length > 42) this.liveTrailPilot.shift();

				// True 2D vector transversal & angular velocity vs locked primary target
				const relVx = target.vx - p.vx;
				const relVy = target.vy - p.vy;
				const radialComp = relVx * ux + relVy * uy;
				const transVx = relVx - radialComp * ux;
				const transVy = relVy - radialComp * uy;
				const transMS = Math.hypot(transVx, transVy);
				st.distKM = Math.round((distM / 1000) * 10) / 10;
				st.transversalMS = Math.round(transMS);
				st.angularRadS = Math.round((transMS / distM) * 10000) / 10000;

				this.liveBeams = this.liveBeams
					.map((b) => ({ ...b, life: b.life - dt }))
					.filter((b) => b.life > 0);
				this.liveFloaters = this.liveFloaters
					.map((f) => ({ ...f, life: f.life - dt, dy: f.dy - 26 * dt }))
					.filter((f) => f.life > 0);

				this.liveAccumSec += dt;
				while (this.liveAccumSec >= 1.0 && !this.liveFinished) {
					this.liveAccumSec -= 1.0;
					this.liveElapsedSec += 1;
					this.stepLiveCombatTick(scrammed);
				}
			},

			stepLiveCombatTick(scrammed) {
				const st = this.liveState;
				const s = this.sim;
				if (!st || !s) return;
				const p = st.pilot;
				const target = this.getLivePrimaryEnemy();
				if (!target) return;
				const off = s.offense || {};
				const nav = s.navigation || {};
				const cap = s.capacitor || {};

				// Always compute live geometry directly against the currently locked target
				const tdx = target.x - p.x;
				const tdy = target.y - p.y;
				const tDistM = Math.max(500, Math.hypot(tdx, tdy));
				const tux = tdx / tDistM;
				const tuy = tdy / tDistM;
				const trvx = target.vx - p.vx;
				const trvy = target.vy - p.vy;
				const tRad = trvx * tux + trvy * tuy;
				const transMS = Math.hypot(trvx - tRad * tux, trvy - tRad * tuy);
				const distKM = tDistM / 1000;
				const angularRadS = transMS / tDistM;

				// Overheat thermal management
				if (this.liveOverheat && !this.liveBurnedOut) {
					this.liveHeatPct = Math.min(100, this.liveHeatPct + 4.5);
					if (this.liveHeatPct >= 100) {
						this.liveBurnedOut = true;
						this.liveOverheat = false;
						this.liveFloaters.push({ x: p.x, y: p.y, text: 'WEAPONS OVERHEATED!', color: '#fb7185', life: 1.5, dy: 0 });
					}
				} else {
					this.liveHeatPct = Math.max(0, this.liveHeatPct - 3.0);
					if (this.liveBurnedOut && this.liveHeatPct <= 50) this.liveBurnedOut = false;
				}
				const heatDmgMult = this.liveBurnedOut ? 0 : (this.liveOverheat ? 1.15 : 1.0);

				// 1. Pilot Applied DPS against locked primary target (Per-Turret CCP Multi-Roll + Expected DPS)
				let pilotTurret = 0, pilotMissile = 0, pilotDrone = 0;
				let expectedTurret = 0, expectedMissile = 0, expectedDrone = 0;
				let hitQualityLabel = 'HITS';
				let turretHitP = 0;
				let turretHits = 0, turretWrecks = 0;
				const hasTurrets = (off.turret_dps || 0) > 0;
				const hasMissiles = (off.missile_dps || 0) > 0;
				const hasDrones = (off.drone_dps || 0) > 0;
				const maxLockKM = (s.targeting && s.targeting.max_targeting_range_km) || 0;
				const outOfLock = maxLockKM > 0 && distKM > maxLockKM;
				const weaponsNeedCap = (cap.weapon_drain_gjs || 0) > 0;
				const weaponsCappedOut = weaponsNeedCap && p.cap <= p.maxCap * 0.04;

				if (!outOfLock && !weaponsCappedOut && hasTurrets && heatDmgMult > 0) {
					const opt = Math.max(off.optimal_range_km || 1, 1);
					const fall = Math.max(off.falloff_range_km || 0.5, 0.5);
					turretHitP = this.ccpTurretHitChance(distKM, opt, fall, off.turret_tracking, angularRadS, target.sigM);
					expectedTurret = off.turret_dps * this.ccpTurretAvgDamageMult(turretHitP) * heatDmgMult;

					// Roll per fitted turret (exact CCP distribution; avoids binary 0 vs 1-shot spikes)
					const gunCount = Math.max(1, (s.fitting && s.fitting.turrets_used) || 4);
					const perGunDPS = (off.turret_dps * heatDmgMult) / gunCount;
					let maxMult = 0;
					for (let g = 0; g < gunCount; g++) {
						const roll = Math.random();
						if (roll < 0.01 && roll < turretHitP) {
							pilotTurret += perGunDPS * 3.0;
							turretWrecks++;
							turretHits++;
							maxMult = Math.max(maxMult, 3.0);
						} else if (roll < turretHitP) {
							const mult = roll + 0.49;
							pilotTurret += perGunDPS * mult;
							turretHits++;
							maxMult = Math.max(maxMult, mult);
						}
					}
					if (turretWrecks > 0) {
						hitQualityLabel = 'WRECKS';
					} else if (turretHits > 0) {
						hitQualityLabel = maxMult > 1.21 ? 'SMASHES' : (maxMult > 0.91 ? 'PENETRATES' : (maxMult > 0.67 ? 'HITS' : 'GLANCES'));
					} else {
						hitQualityLabel = 'MISS';
					}
				}
				if (!outOfLock && hasMissiles && heatDmgMult > 0) {
					const mRange = off.missile_range_km || Math.max(off.optimal_range_km || 28, 28);
					if (distKM <= mRange) {
						const eSpd = Math.hypot(target.vx, target.vy);
						pilotMissile = off.missile_dps * this.ccpMissileApplication(target.sigM, eSpd, off.missile_exp_radius_m, off.missile_exp_vel_ms, off.missile_drf) * heatDmgMult;
						expectedMissile = pilotMissile;
					}
				}
				if (!outOfLock && hasDrones) {
					const dRange = off.drone_range_km || 45;
					if (distKM <= dRange) {
						const eSpd = Math.hypot(target.vx, target.vy);
						const dHit = this.ccpTurretHitChance(1.5, 2.5, 2.5, 85, eSpd / 1500, target.sigM);
						pilotDrone = off.drone_dps * this.ccpTurretAvgDamageMult(dHit);
						expectedDrone = pilotDrone;
					}
				}
				const pilotTotal = pilotTurret + pilotMissile + pilotDrone;
				const expectedTotal = expectedTurret + expectedMissile + expectedDrone;
				const baseMaxDPS = Math.max(1, (off.turret_dps || 0) * heatDmgMult + (off.missile_dps || 0) * heatDmgMult + (off.drone_dps || 0));

				// Rolling 3-second dealt DPS + exact CCP Expected DPS & Fire Status
				if (!Array.isArray(st.pilotDmgHistory)) st.pilotDmgHistory = [];
				st.pilotDmgHistory.push(pilotTotal);
				if (st.pilotDmgHistory.length > 3) st.pilotDmgHistory.shift();
				const rollingDPS = st.pilotDmgHistory.reduce((a, b) => a + b, 0) / st.pilotDmgHistory.length;

				st.pilotExpectedDPS = Math.round(expectedTotal * 10) / 10;
				st.pilotAppliedDPS = Math.round(rollingDPS * 10) / 10;
				st.pilotHitPct = hasTurrets && !hasMissiles && !hasDrones
					? Math.round(turretHitP * 100)
					: Math.min(100, Math.round((expectedTotal / baseMaxDPS) * 100));

				if (!hasTurrets && !hasMissiles && !hasDrones) {
					st.pilotFireStatus = 'NO WEAPONS';
				} else if (outOfLock) {
					st.pilotFireStatus = 'OUT OF LOCK';
				} else if (weaponsCappedOut && !hasMissiles && !hasDrones) {
					st.pilotFireStatus = 'CAPPED OUT';
				} else if (this.liveBurnedOut && !hasDrones) {
					st.pilotFireStatus = 'OVERHEATED';
				} else if (expectedTotal < 1) {
					st.pilotFireStatus = 'OUT OF RANGE';
				} else {
					st.pilotFireStatus = 'OK';
				}

				if (outOfLock) {
					this.liveFloaters.push({ x: target.x, y: target.y, text: 'OUT OF LOCK', color: '#f59e0b', life: 0.9, dy: 0 });
				} else if (weaponsCappedOut && pilotTotal === 0) {
					this.liveFloaters.push({ x: p.x, y: p.y, text: 'CAPPED OUT!', color: '#fb7185', life: 0.95, dy: 0 });
				} else if (pilotTotal > 0) {
					this.liveBeams.push({ x1: p.x, y1: p.y, x2: target.x, y2: target.y, color: pilotMissile > pilotTurret ? '#fbbf24' : '#38bdf8', life: 0.45, maxLife: 0.45 });
					this.liveFloaters.push({ x: target.x, y: target.y, text: (pilotTurret > 0 ? hitQualityLabel + ' ' : '') + Math.round(pilotTotal), color: hitQualityLabel === 'WRECKS' ? '#fbbf24' : '#34d399', life: 1.05, dy: 0 });
				} else if (st.pilotFireStatus === 'OUT OF RANGE') {
					this.liveFloaters.push({ x: target.x, y: target.y, text: 'OUT OF RANGE', color: '#f59e0b', life: 0.85, dy: 0 });
				} else if (hasTurrets && !this.liveBurnedOut) {
					this.liveFloaters.push({ x: target.x, y: target.y, text: 'MISS', color: '#94a3b8', life: 0.85, dy: 0 });
				}

				// 2. Sum Enemy Applied DPS & Neut from ALL surviving ships in the wave
				const pilotSig = scrammed ? (nav.scrammed_signature_m || 125) : (nav.signature_radius_m || 125);
				let totalEnemyApplied = 0;
				let totalNeutGJs = 0;
				let weightedProf = { em: 0, thermal: 0, kinetic: 0, explosive: 0 };
				for (const en of st.enemies) {
					if (!en.alive) continue;
					const edx = en.x - p.x;
					const edy = en.y - p.y;
					const edM = Math.max(500, Math.hypot(edx, edy));
					const eux = edx / edM, euy = edy / edM;
					const rvx = en.vx - p.vx, rvy = en.vy - p.vy;
					const rad = rvx * eux + rvy * euy;
					const eAng = Math.hypot(rvx - rad * eux, rvy - rad * euy) / edM;
					const eHitP = this.ccpTurretHitChance(edM / 1000, en.optKM, en.fallKM, en.tracking, eAng, pilotSig);
					const eApp = en.dps * this.ccpTurretAvgDamageMult(eHitP);
					totalEnemyApplied += eApp;
					if (en.neutGJs > 0 && edM <= 24000) totalNeutGJs += en.neutGJs;
					const dp = en.dmgProfile || { em: 0.25, thermal: 0.25, kinetic: 0.25, explosive: 0.25 };
					weightedProf.em += (dp.em || 0) * eApp;
					weightedProf.thermal += (dp.thermal || 0) * eApp;
					weightedProf.kinetic += (dp.kinetic || 0) * eApp;
					weightedProf.explosive += (dp.explosive || 0) * eApp;
					if (eApp > 4) {
						this.liveBeams.push({ x1: en.x, y1: en.y, x2: p.x, y2: p.y, color: '#fb7185', life: 0.38, maxLife: 0.38 });
					}
				}
				st.enemyAppliedDPS = Math.round(totalEnemyApplied * 10) / 10;
				if (totalEnemyApplied > 5) {
					this.liveFloaters.push({ x: p.x, y: p.y, text: '-' + Math.round(totalEnemyApplied), color: '#fb7185', life: 0.95, dy: 0 });
				}
				if (totalEnemyApplied > 0) {
					weightedProf.em /= totalEnemyApplied;
					weightedProf.thermal /= totalEnemyApplied;
					weightedProf.kinetic /= totalEnemyApplied;
					weightedProf.explosive /= totalEnemyApplied;
				} else {
					weightedProf = target.dmgProfile;
				}

				// 3. Per-Module Capacitor & Charge Simulation (with EVE Auto-Stop when Cap or Charges run out)
				const liveMods = st.modules || [];
				// 3a. Active Capacitor Boosters inject cap on cycle completion (or immediately if cap < 60%)
				for (const m of liveMods) {
					if (m.category !== 'cap_booster' || !m.active) continue;
					m.cycleAccum = (m.cycleAccum || 0) + 1;
					const cyc = Math.max(1, m.cycle_sec || 12);
					if (m.cycleAccum >= cyc || (m.cycleAccum === 1 && p.cap < p.maxCap * 0.60)) {
						if (m.charges > 0) {
							const inj = m.cap_inject_gj || 400;
							p.cap = Math.min(p.maxCap, p.cap + inj);
							m.charges -= 1;
							m.cycleAccum = 0;
							this.liveFloaters.push({ x: p.x, y: p.y, text: '+' + Math.round(inj) + ' GJ', color: '#fde047', life: 1.0, dy: -4 });
						}
						if (m.charges <= 0) {
							m.active = false;
							m.stopReason = 'EMPTY';
							this.liveFloaters.push({ x: p.x, y: p.y, text: 'CAP BOOSTER EMPTY!', color: '#f59e0b', life: 1.3, dy: -8 });
						}
					}
				}

				// 3b. Sum exact capacitor drain from currently active modules + firing cap-using weapons + enemy Neuts
				const capFrac = Math.max(0.01, Math.min(1.0, p.cap / p.maxCap));
				const capRegen = 4.0 * (cap.peak_recharge_gjs || 15) * Math.sqrt(capFrac) * (1 - Math.sqrt(capFrac));
				let liveDrain = 0;
				for (const m of liveMods) {
					if (m.active && (m.cap_drain_gjs || 0) > 0) {
						liveDrain += m.cap_drain_gjs;
					}
				}
				if (weaponsNeedCap && !weaponsCappedOut && !outOfLock && !this.liveBurnedOut) {
					liveDrain += (cap.weapon_drain_gjs || 0);
				}
				if (this.duelEnemyNeut && distKM <= 24 && totalNeutGJs === 0) totalNeutGJs = 16;
				liveDrain += totalNeutGJs;
				p.cap = Math.min(p.maxCap, Math.max(0, p.cap + capRegen - liveDrain));

				// 3c. Auto-stop modules whose charges ran out (ASB/AAR) or whose capacitor requirement cannot be met
				let anyCapAutoStopped = false;
				for (const m of liveMods) {
					if (!m.active) continue;
					if (m.uses_charges && m.category !== 'cap_booster') {
						m.cycleAccum = (m.cycleAccum || 0) + 1;
						const cyc = Math.max(1, m.cycle_sec || 5);
						if (m.cycleAccum >= cyc) {
							m.cycleAccum -= cyc;
							m.charges = Math.max(0, (m.charges || 0) - 1);
							if (m.charges <= 0) {
								m.active = false;
								m.stopReason = 'EMPTY';
								this.liveFloaters.push({ x: p.x, y: p.y, text: 'CHARGES EMPTY!', color: '#f59e0b', life: 1.3, dy: -6 });
								continue;
							}
						}
					}
					if ((m.cap_need_gj || 0) > 0 || (m.cap_drain_gjs || 0) > 0) {
						const minRequired = Math.max(m.cap_need_gj || 0, p.maxCap * 0.03);
						if (p.cap < minRequired) {
							m.active = false;
							m.stopReason = 'CAP';
							anyCapAutoStopped = true;
						}
					}
				}
				st.cappedOut = p.cap <= p.maxCap * 0.04;
				if (anyCapAutoStopped) {
					this.liveFloaters.push({ x: p.x, y: p.y, text: 'CAP EMPTY — MODULES STOPPED!', color: '#fb7185', life: 1.4, dy: -10 });
				}

				// 4. Pilot 3-Layer Tank (Shield -> Armor -> Hull) using LIVE active reppers & LIVE active hardeners
				if (p.maxShield > 0 && p.shield > 0) {
					const sf = Math.max(0.01, Math.min(1.0, p.shield / p.maxShield));
					p.shield = Math.min(p.maxShield, p.shield + 4.0 * (s.passive_shield_peak_hps || 0) * Math.sqrt(sf) * (1 - Math.sqrt(sf)));
				}
				let liveShieldRep = 0;
				let liveArmorRep = 0;
				for (const m of liveMods) {
					if (!m.active) continue;
					if (m.category === 'shield_rep') liveShieldRep += (m.shield_rep_hps || 0);
					if (m.category === 'armor_rep') liveArmorRep += (m.armor_rep_hps || 0);
				}
				if (liveShieldRep > 0 && p.maxShield > 0) p.shield = Math.min(p.maxShield, p.shield + liveShieldRep);
				if (liveArmorRep > 0 && p.maxArmor > 0 && p.armor < p.maxArmor) p.armor = Math.min(p.maxArmor, p.armor + liveArmorRep);

				const liveShieldRes = this.computeLiveResists(s.base_shield_resists || (s.shield && s.shield.resists), liveMods, 'shield_hardener', 'shield_res_bon');
				const liveArmorRes = this.computeLiveResists(s.base_armor_resists || (s.armor && s.armor.resists), liveMods, 'armor_hardener', 'armor_res_bon');
				const sM = this.liveLayerDmgMult({ resists: liveShieldRes }, weightedProf);
				const aM = this.liveLayerDmgMult({ resists: liveArmorRes }, weightedProf);
				const hM = this.liveLayerDmgMult(s.structure, weightedProf);
				let rem = totalEnemyApplied;
				if (p.shield > 0 && rem > 0) {
					const d = rem * sM;
					if (d <= p.shield) { p.shield -= d; rem = 0; } else { rem -= p.shield / sM; p.shield = 0; }
				}
				if (p.armor > 0 && rem > 0) {
					const d = rem * aM;
					if (d <= p.armor) { p.armor -= d; rem = 0; } else { rem -= p.armor / aM; p.armor = 0; }
				}
				if (rem > 0) p.hull = Math.max(0, p.hull - rem * hM);

				// 5. Primary Target HP update & Multi-Wave Progression
				target.hp = Math.min(target.maxHP, Math.max(0, target.hp + (target.activeTank || 0) - pilotTotal));
				if (target.hp <= 0) {
					target.alive = false;
					this.liveFloaters.push({ x: target.x, y: target.y, text: 'DESTROYED!', color: '#fbbf24', life: 1.4, dy: -8 });
					const nextAlive = st.enemies.find((en) => en.alive);
					if (nextAlive) {
						st.targetId = nextAlive.id;
						st.enemy = nextAlive;
					} else if (st.waveQueue && st.waveQueue.length > 0) {
						// Spawn next sequential wave!
						const nextSpecs = st.waveQueue.shift();
						st.waveNum += 1;
						st.enemies = this.spawnWaveEnemies(nextSpecs, st.waveNum);
						st.targetId = st.enemies[0].id;
						st.enemy = st.enemies[0];
						this.liveBannerText = '⚡ WAVE ' + st.waveNum + ' / ' + st.totalWaves + ' INCOMING!';
						this.liveBannerLife = 2.4;
					} else {
						this.liveFinished = true;
						this.liveOutcome = 'VICTORY';
						this.pauseLiveArena();
					}
				}
				if (p.hull <= 0) {
					this.liveFinished = true;
					this.liveOutcome = 'DEFEAT';
					this.pauseLiveArena();
				}
			},

			drawLiveArenaCanvas() {
				const canvas = this.$refs.liveArenaCanvas;
				const st = this.liveState;
				if (!canvas || !st) return;
				const dpr = window.devicePixelRatio || 1;
				const w = canvas.clientWidth || 560;
				const h = canvas.clientHeight || 340;
				if (canvas.width !== Math.floor(w * dpr) || canvas.height !== Math.floor(h * dpr)) {
					canvas.width = Math.floor(w * dpr);
					canvas.height = Math.floor(h * dpr);
				}
				const ctx = canvas.getContext('2d');
				ctx.save();
				ctx.scale(dpr, dpr);
				ctx.clearRect(0, 0, w, h);

				const cx = w / 2;
				const cy = h / 2;
				let maxCoordM = Math.max(16000, Math.hypot(st.pilot.x, st.pilot.y) * 1.45);
				for (const en of (st.enemies || [])) {
					if (en.alive) maxCoordM = Math.max(maxCoordM, Math.hypot(en.x, en.y) * 1.45);
				}
				const pxPerM = (Math.min(w, h) * 0.44) / maxCoordM;
				st.lastPxPerM = pxPerM;
				const toX = (m) => cx + m * pxPerM;
				const toY = (m) => cy + m * pxPerM;

				// Deep space tactical grid
				ctx.strokeStyle = 'rgba(139, 92, 246, 0.13)';
				ctx.lineWidth = 1;
				for (const rKM of [10, 20, 30, 45]) {
					const rPx = rKM * 1000 * pxPerM;
					if (rPx < Math.max(w, h) * 0.7) {
						ctx.beginPath();
						ctx.arc(cx, cy, rPx, 0, Math.PI * 2);
						ctx.stroke();
					}
				}

				const px = toX(st.pilot.x), py = toY(st.pilot.y);
				const optKM = (this.sim && this.sim.offense && this.sim.offense.optimal_range_km) || 0;
				if (optKM > 0) {
					ctx.save();
					ctx.strokeStyle = 'rgba(52, 211, 153, 0.25)';
					ctx.setLineDash([4, 4]);
					ctx.lineWidth = 1.2;
					ctx.beginPath();
					ctx.arc(px, py, optKM * 1000 * pxPerM, 0, Math.PI * 2);
					ctx.stroke();
					ctx.restore();
				}

				// Trails
				const drawTrail = (pts, color) => {
					if (!pts || pts.length < 2) return;
					ctx.save();
					ctx.strokeStyle = color;
					ctx.lineWidth = 1.5;
					ctx.beginPath();
					pts.forEach((pt, idx) => {
						const tx = toX(pt.x), ty = toY(pt.y);
						if (idx === 0) ctx.moveTo(tx, ty); else ctx.lineTo(tx, ty);
					});
					ctx.stroke();
					ctx.restore();
				};
				drawTrail(this.liveTrailPilot, 'rgba(56, 189, 248, 0.42)');
				for (const en of (st.enemies || [])) {
					if (en.alive) drawTrail(en.trail, 'rgba(244, 63, 94, 0.30)');
				}

				// Range line to locked primary target
				const target = this.getLivePrimaryEnemy();
				if (target && target.alive) {
					const tx = toX(target.x), ty = toY(target.y);
					ctx.save();
					ctx.strokeStyle = 'rgba(251, 191, 36, 0.40)';
					ctx.setLineDash([3, 4]);
					ctx.beginPath();
					ctx.moveTo(px, py); ctx.lineTo(tx, ty);
					ctx.stroke();
					ctx.restore();
					ctx.fillStyle = 'rgba(251, 191, 36, 0.92)';
					ctx.font = 'bold 10px monospace';
					ctx.textAlign = 'center';
					ctx.fillText(st.distKM + ' km', (px + tx) / 2, (py + ty) / 2 - 6);
				}

				// Weapon beams / missile tracers
				for (const b of this.liveBeams) {
					const alpha = Math.max(0, b.life / b.maxLife);
					ctx.save();
					ctx.globalAlpha = alpha;
					ctx.strokeStyle = b.color;
					ctx.lineWidth = 2.2;
					ctx.beginPath();
					ctx.moveTo(toX(b.x1), toY(b.y1));
					ctx.lineTo(toX(b.x2), toY(b.y2));
					ctx.stroke();
					ctx.restore();
				}

				// Ship chevron helper
				const drawShip = (x, y, heading, fill, glow, label, isLocked, hpFrac) => {
					if (isLocked) {
						// Crisp EVE gold target-lock reticle brackets
						ctx.save();
						ctx.strokeStyle = '#fbbf24';
						ctx.lineWidth = 1.6;
						ctx.setLineDash([5, 3]);
						ctx.beginPath();
						ctx.arc(x, y, 16, 0, Math.PI * 2);
						ctx.stroke();
						ctx.restore();
					}
					ctx.save();
					ctx.translate(x, y);
					ctx.rotate(heading);
					ctx.shadowColor = glow;
					ctx.shadowBlur = 11;
					ctx.fillStyle = fill;
					ctx.beginPath();
					ctx.moveTo(10, 0); ctx.lineTo(-7, -6); ctx.lineTo(-4, 0); ctx.lineTo(-7, 6);
					ctx.closePath();
					ctx.fill();
					ctx.restore();

					// Mini HP bar above enemy ships
					if (hpFrac !== null) {
						ctx.fillStyle = 'rgba(15, 23, 42, 0.85)';
						ctx.fillRect(x - 16, y - 22, 32, 3.5);
						ctx.fillStyle = isLocked ? '#fbbf24' : '#fb7185';
						ctx.fillRect(x - 16, y - 22, 32 * Math.max(0, Math.min(1, hpFrac)), 3.5);
					}

					ctx.fillStyle = isLocked ? '#fde68a' : '#e2e8f0';
					ctx.font = 'bold 9.5px monospace';
					ctx.textAlign = 'left';
					ctx.fillText(label, x + 13, y - 6);
				};

				drawShip(px, py, st.pilot.heading, '#38bdf8', 'rgba(56,189,248,0.8)', 'YOU', false, null);
				for (const en of (st.enemies || [])) {
					if (!en.alive) continue;
					drawShip(
						toX(en.x), toY(en.y), en.heading,
						en.id === st.targetId ? '#f43f5e' : '#fb7185',
						'rgba(244,63,94,0.8)',
						en.name,
						en.id === st.targetId,
						en.hp / Math.max(1, en.maxHP)
					);
				}

				// Floating combat text
				for (const f of this.liveFloaters) {
					ctx.save();
					ctx.globalAlpha = Math.min(1, f.life);
					ctx.fillStyle = f.color;
					ctx.font = 'bold 11px monospace';
					ctx.textAlign = 'center';
					ctx.fillText(f.text, toX(f.x), toY(f.y) - 18 + f.dy);
					ctx.restore();
				}

				// Wave Transition Flash Banner
				if (this.liveBannerLife > 0 && this.liveBannerText) {
					ctx.save();
					ctx.globalAlpha = Math.min(1, this.liveBannerLife);
					ctx.fillStyle = 'rgba(15, 23, 42, 0.78)';
					ctx.fillRect(0, 14, w, 32);
					ctx.fillStyle = '#fbbf24';
					ctx.font = 'bold 13px monospace';
					ctx.textAlign = 'center';
					ctx.fillText(this.liveBannerText, w / 2, 35);
					ctx.restore();
				}

				// Victory / Defeat overlay banner
				if (this.liveFinished) {
					ctx.fillStyle = 'rgba(9, 13, 28, 0.75)';
					ctx.fillRect(0, h / 2 - 30, w, 60);
					ctx.fillStyle = this.liveOutcome === 'VICTORY' ? '#34d399' : '#fb7185';
					ctx.font = 'bold 17px monospace';
					ctx.textAlign = 'center';
					const winLabel = this.liveMode === 'wave'
						? ('SITE CLEARED IN ' + this.liveElapsedSec + 's!' + (st.bountyISK > 0 ? (' (+' + this.formatISK(st.bountyISK) + ')') : ''))
						: ('TARGET DESTROYED IN ' + this.liveElapsedSec + 's!');
					ctx.fillText(
						this.liveOutcome === 'VICTORY' ? winLabel : ('SHIP DESTROYED AT ' + this.liveElapsedSec + 's'),
						w / 2,
						h / 2 + 6
					);
				}

				ctx.restore();
			},

			duelScrubPoint() {
				if (!this.duelResult || !this.duelResult.points || this.duelResult.points.length === 0) return null;
				const idx = Math.max(0, Math.min(this.duelResult.points.length - 1, this.duelScrubIdx));
				return this.duelResult.points[idx];
			},

			duelTimelineSVG() {
				if (!this.duelResult || !this.duelResult.points || this.duelResult.points.length < 2) return '';
				const pts = this.duelResult.points;
				const W = 560, H = 170, padL = 34, padR = 14, padT = 14, padB = 22;
				const innerW = W - padL - padR;
				const innerH = H - padT - padB;
				const maxT = Math.max(this.duelResult.duration_sec || 1, 1);

				const xOf = (sec) => (padL + (sec / maxT) * innerW).toFixed(1);
				const yOf = (pct) => (padT + (1 - Math.max(0, Math.min(100, pct)) / 100) * innerH).toFixed(1);

				const poly = (getter) => pts.map((p) => `${xOf(p.second)},${yOf(getter(p))}`).join(' ');

				let svg = '';
				// Horizontal grid lines (0%, 50%, 100%)
				for (const pct of [0, 50, 100]) {
					const y = yOf(pct);
					svg += `<line x1="${padL}" y1="${y}" x2="${W - padR}" y2="${y}" stroke="rgba(148,163,184,0.16)" stroke-dasharray="3 4"></line>`;
					svg += `<text x="${padL - 5}" y="${Number(y) + 3}" text-anchor="end" fill="#94a3b8" font-size="9" font-family="monospace">${pct}%</text>`;
				}
				// Pilot HP (Emerald), Enemy HP (Rose), Pilot Cap (Amber dashed)
				svg += `<polyline fill="none" stroke="#34d399" stroke-width="2.4" points="${poly((p) => p.pilot_hp_pct)}"></polyline>`;
				svg += `<polyline fill="none" stroke="#fb7185" stroke-width="2.4" points="${poly((p) => p.enemy_hp_pct)}"></polyline>`;
				svg += `<polyline fill="none" stroke="#fbbf24" stroke-width="1.5" stroke-dasharray="4 3" points="${poly((p) => p.pilot_cap_pct)}"></polyline>`;

				// Cap Burnout Marker
				if (this.duelResult.cap_burnout_sec > 0) {
					const bx = xOf(this.duelResult.cap_burnout_sec);
					svg += `<line x1="${bx}" y1="${padT}" x2="${bx}" y2="${H - padB}" stroke="#f59e0b" stroke-width="1.2" stroke-dasharray="2 2"></line>`;
					svg += `<text x="${bx}" y="${padT + 9}" text-anchor="middle" fill="#fbbf24" font-size="8.5" font-family="monospace">CAP DRY ${this.duelResult.cap_burnout_sec}s</text>`;
				}

				// Interactive Scrubber Vertical Line
				const sp = this.duelScrubPoint();
				if (sp) {
					const sx = xOf(sp.second);
					svg += `<line x1="${sx}" y1="${padT}" x2="${sx}" y2="${H - padB}" stroke="#e2e8f0" stroke-width="1.2"></line>`;
					svg += `<circle cx="${sx}" cy="${yOf(sp.pilot_hp_pct)}" r="3.8" fill="#34d399" stroke="#0f172a" stroke-width="1.2"></circle>`;
					svg += `<circle cx="${sx}" cy="${yOf(sp.enemy_hp_pct)}" r="3.8" fill="#fb7185" stroke="#0f172a" stroke-width="1.2"></circle>`;
					svg += `<text x="${sx}" y="${H - 6}" text-anchor="middle" fill="#e2e8f0" font-size="9" font-family="monospace">t=${sp.second}s</text>`;
				}
				return svg;
			},

			// =================================================================
			// Phase 4: Embedded Background AI Tactical Audit + 1-Click Swap
			// =================================================================
			async runAIAudit() {
				this.aiAuditing = true;
				try {
					const res = await fetch('/tactical/api/ai-audit', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify(this.fit),
					});
					const data = await res.json();
					if (res.ok) {
						this.aiAudit = data;
						this.notify(data.source === 'ai_cached' ? 'AI Audit loaded instantly (cached)' : 'Tactical Audit ready');
					}
				} catch (_) {
					this.notify('Failed to run Tactical Audit');
				} finally {
					this.aiAuditing = false;
				}
			},

			applyAISwap(swap) {
				if (!swap || !swap.suggested_type_id) {
					this.notify('Search "' + (swap && swap.suggested_module) + '" in Module Drawer to equip');
					return;
				}
				this.equipModuleToSlot(
					{ type_id: swap.suggested_type_id, name: swap.suggested_module, group_name: '' },
					swap.slot_kind || 'mid'
				);
			},

			// =================================================================
			// Phase 5: D-Scan Instant Threat Radar & Combat Log Post-Mortem
			// =================================================================
			loadSampleDScan() {
				this.dscanInput = "16240\tUedama Ganker 1\tCatalyst\t0.4 AU\n16240\tUedama Ganker 2\tCatalyst\t0.4 AU\n16240\tUedama Ganker 3\tCatalyst\t0.4 AU\n17918\tCombat Scanner Probe\tCombat Scanner Probe\t1,200 km\n11198\tGate Scout\tStiletto\t850 km";
				this.runDScan();
			},

			async runDScan() {
				if (!this.dscanInput.trim()) return;
				this.dscanRunning = true;
				this.dscanError = '';
				try {
					const res = await fetch('/tactical/api/dscan', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ raw: this.dscanInput }),
					});
					const data = await res.json();
					if (!res.ok) {
						this.dscanError = data.error || 'Failed to parse D-Scan';
						return;
					}
					this.dscanResult = data;
				} catch (_) {
					this.dscanError = 'Network error analyzing D-Scan';
				} finally {
					this.dscanRunning = false;
				}
			},

			loadSampleCombatLog() {
				this.combatLogInput = "[ 2026.11.27 14:22:01 ] (combat) 340 from Sansha's Centurion - Penetrates\n[ 2026.11.27 14:22:03 ] (combat) 290 from Sansha's Centurion - Hits\n[ 2026.11.27 14:22:05 ] (combat) 410 to Sansha's Centurion - Smashes\n[ 2026.11.27 14:22:07 ] (combat) 85 from Sansha's Frigate - Glances Off\n[ 2026.11.27 14:22:09 ] (combat) Energy Neutralizer drained 60 GJ\n[ 2026.11.27 14:22:11 ] (combat) 480 to Sansha's Centurion - Wrecks";
				this.runCombatLog();
			},

			async runCombatLog() {
				if (!this.combatLogInput.trim()) return;
				this.combatLogRunning = true;
				this.combatLogError = '';
				try {
					const res = await fetch('/tactical/api/combat-log', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ raw: this.combatLogInput }),
					});
					const data = await res.json();
					if (!res.ok) {
						this.combatLogError = data.error || 'Failed to parse Combat Log';
						return;
					}
					this.combatLogResult = data;
				} catch (_) {
					this.combatLogError = 'Network error parsing Combat Log';
				} finally {
					this.combatLogRunning = false;
				}
			},

			// =================================================================
			// Batch 3: Fly Today (T2 -> Beginner Meta/T1) & Combat ROI Bridge
			// =================================================================
			async runFlyToday() {
				this.flyTodayRunning = true;
				try {
					const res = await fetch('/tactical/api/fly-today', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify(this.fit),
					});
					const data = await res.json();
					if (!res.ok) {
						this.notify(data.error || 'Could not adapt fit');
						return;
					}
					if (data.simulation) {
						this.sim = data.simulation;
						this.fit = data.simulation.fit;
					}
					if (data.swapped_count > 0) {
						this.notify('Adapted ' + data.swapped_count + ' T2 modules for beginners (Saved ' + formatISK(data.isk_saved) + ')');
					} else {
						this.notify('Fit is already beginner-friendly (no Tech 2 swaps needed)');
					}
				} catch (_) {
					this.notify('Network error adapting fit');
				} finally {
					this.flyTodayRunning = false;
				}
			},

			roiMetrics() {
				const cost = (this.sim && this.sim.total_fit_cost_isk) || 0;
				const act = this.roiActivities.find((a) => a.key === this.roiActivityKey) || this.roiActivities[1];
				const hrs = act.iskPerHour > 0 ? cost / act.iskPerHour : 0;
				let risk = 'SAFE';
				if (hrs > 6) risk = 'HIGH EXPOSURE';
				else if (hrs > 2.5) risk = 'MODERATE';
				return {
					iskPerHour: act.iskPerHour,
					paybackHours: Math.round(hrs * 10) / 10,
					risk,
					barPct: Math.min(100, Math.round((hrs / 8) * 100)),
				};
			},

			rangeCurveSVG() {
				if (!this.sim || !this.sim.range_curve || this.sim.range_curve.length < 2) return '';
				const pts = this.sim.range_curve;
				const W = 560, H = 128, padL = 38, padR = 12, padT = 12, padB = 20;
				const innerW = W - padL - padR;
				const innerH = H - padT - padB;
				const maxDPS = Math.max(10, ...pts.map((p) => p.applied_dps));
				const maxKM = 80;

				const xOf = (km) => (padL + (Math.min(km, maxKM) / maxKM) * innerW).toFixed(1);
				const yOf = (dps) => (padT + (1 - Math.max(0, dps) / maxDPS) * innerH).toFixed(1);

				const linePts = pts.map((p) => `${xOf(p.distance_km)},${yOf(p.applied_dps)}`).join(' ');
				const areaPts = `${xOf(0)},${yOf(0)} ${linePts} ${xOf(pts[pts.length - 1].distance_km)},${yOf(0)}`;

				let svg = '';
				for (const frac of [0, 0.5, 1]) {
					const y = yOf(maxDPS * frac);
					svg += `<line x1="${padL}" y1="${y}" x2="${W - padR}" y2="${y}" stroke="rgba(148,163,184,0.14)" stroke-dasharray="3 4"></line>`;
					svg += `<text x="${padL - 5}" y="${Number(y) + 3}" text-anchor="end" fill="#94a3b8" font-size="8.5" font-family="monospace">${Math.round(maxDPS * frac)}</text>`;
				}
				svg += `<polygon points="${areaPts}" fill="rgba(56,189,248,0.18)"></polygon>`;
				svg += `<polyline fill="none" stroke="#38bdf8" stroke-width="2.2" points="${linePts}"></polyline>`;

				// Synced vertical crosshair matching 2D Radar Target Distance
				const cx = xOf(this.radarTargetDistKM);
				svg += `<line x1="${cx}" y1="${padT}" x2="${cx}" y2="${H - padB}" stroke="#fbbf24" stroke-width="1.5" stroke-dasharray="3 2"></line>`;
				svg += `<text x="${cx}" y="${H - 5}" text-anchor="middle" fill="#fbbf24" font-size="8.5" font-family="monospace">${this.radarTargetDistKM} km</text>`;
				return svg;
			},

			// =================================================================
			// Batch 5: Skill-Gap Lock Helpers, Interactive Ammo Picker, & Compare
			// =================================================================
			isSlotLocked(slotKey) {
				if (!this.sim || !this.sim.locked_slot_keys) return false;
				return this.sim.locked_slot_keys.includes(slotKey);
			},

			suggestedChargesForModule(mod) {
				if (!mod || !mod.name) return [];
				const low = mod.name.toLowerCase();
				if (low.includes('pulse') || low.includes('beam') || low.includes('laser')) {
					return [
						{ type_id: 237, name: 'Multifrequency M', tag: 'Short • High DPS' },
						{ type_id: 12814, name: 'Scorch M', tag: 'Long • T2 Pulse' },
						{ type_id: 12818, name: 'Conflagration M', tag: 'Close • Max DPS' },
						{ type_id: 243, name: 'Radio M', tag: 'Max Range' },
					];
				}
				if (low.includes('missile') || low.includes('launcher')) {
					return [
						{ type_id: 209, name: 'Scourge Light Missile', tag: 'Kinetic' },
						{ type_id: 210, name: 'Inferno Light Missile', tag: 'Thermal' },
						{ type_id: 211, name: 'Mjolnir Light Missile', tag: 'EM' },
						{ type_id: 212, name: 'Nova Light Missile', tag: 'Explosive' },
					];
				}
				if (low.includes('blaster') || low.includes('railgun')) {
					return [
						{ type_id: 222, name: 'Antimatter Charge M', tag: 'High DPS' },
						{ type_id: 12789, name: 'Void M', tag: 'Max Close DPS' },
						{ type_id: 12791, name: 'Null M', tag: 'Extended Range' },
						{ type_id: 216, name: 'Iron Charge M', tag: 'Long Range' },
					];
				}
				if (low.includes('autocannon') || low.includes('artillery')) {
					return [
						{ type_id: 192, name: 'EMP M', tag: 'EM Damage' },
						{ type_id: 193, name: 'Phased Plasma M', tag: 'Thermal' },
						{ type_id: 194, name: 'Fusion M', tag: 'Explosive' },
						{ type_id: 12779, name: 'Barrage M', tag: 'Falloff Range' },
					];
				}
				return [];
			},

			loadChargeOnSlot(kind, index, charge, applyAllSame) {
				const targetMod = this.getModuleAt(kind, index);
				if (!targetMod) return;
				const applyOne = (m) => {
					m.charge_type_id = charge ? charge.type_id : 0;
					m.charge_name = charge ? charge.name : '';
				};
				if (applyAllSame) {
					for (const m of (this.fit.modules || [])) {
						if (m.slot_kind === kind && m.type_id === targetMod.type_id) {
							applyOne(m);
						}
					}
					this.notify(charge ? ('Loaded ' + charge.name + ' into all matching weapons') : 'Unloaded matching weapons');
				} else {
					applyOne(targetMod);
					this.notify(charge ? ('Loaded ' + charge.name) : 'Unloaded charge');
				}
				this.runSimulate();
			},

			allDoctrineOptions() {
				const opts = [];
				if (this.fit && (this.fit.ship_type_id || this.fit.ship_name)) {
					opts.push({
						id: 'current',
						label: '[Current Wheel] ' + (this.fit.name || this.fit.ship_name || 'Active Fit'),
						fit: this.fit,
					});
				}
				for (const pr of this.presets) {
					opts.push({ id: 'preset:' + pr.key, label: '[Starter] ' + pr.name, fit: pr.fit });
				}
				for (const sf of this.savedFittings) {
					opts.push({ id: 'saved:' + sf.id, label: '[Saved] ' + sf.name, fit: sf.fit });
				}
				return opts;
			},

			findDoctrineFit(id) {
				if (id === 'current') {
					return deepClone(this.fit);
				}
				const found = this.allDoctrineOptions().find((o) => o.id === id);
				if (!found || !found.fit) return null;
				const cloned = deepClone(found.fit);
				if (this.fit && this.fit.skill_profile) {
					cloned.skill_profile = this.fit.skill_profile;
				}
				if (this.fit && this.fit.target_preset && !cloned.target_preset) {
					cloned.target_preset = this.fit.target_preset;
				}
				return cloned;
			},

			openCompareModal() {
				this.compareKeyA = 'current';
				const opts = this.allDoctrineOptions();
				if (!this.compareKeyB || this.compareKeyB === 'current') {
					const fallback = opts.find((o) => o.id !== 'current');
					this.compareKeyB = fallback ? fallback.id : '';
				}
				this.compareError = '';
				this.compareModalOpen = true;
				if (this.compareKeyA && this.compareKeyB) {
					this.runFitComparison();
				}
			},

			async runFitComparison() {
				const fitA = this.findDoctrineFit(this.compareKeyA);
				const fitB = this.findDoctrineFit(this.compareKeyB);
				if (!fitA || !fitB) {
					this.compareError = 'Select two fits to compare.';
					this.notify('Select two fits to compare');
					return;
				}
				this.compareRunning = true;
				this.compareError = '';
				try {
					const res = await fetch('/tactical/api/compare-fits', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ fit_a: fitA, fit_b: fitB }),
					});
					const data = await res.json();
					if (res.ok) {
						this.compareResult = data;
					} else {
						this.compareError = data.error || 'Failed to compare fits';
					}
				} catch (_) {
					this.compareError = 'Network error comparing fits';
					this.notify('Failed to compare fits');
				} finally {
					this.compareRunning = false;
				}
			},

			compareDeltaLabel(valA, valB, suffix, isISK) {
				const a = Number(valA || 0);
				const b = Number(valB || 0);
				const diff = b - a;
				if (Math.abs(diff) < 0.05) return '0' + (suffix ? (' ' + suffix) : '');
				const sign = diff > 0 ? '+' : '-';
				const abs = Math.abs(diff);
				if (isISK) return sign + this.formatISK(abs);
				const rounded = abs >= 100 ? Math.round(abs).toLocaleString() : (Math.round(abs * 10) / 10);
				return sign + rounded + (suffix ? (' ' + suffix) : '');
			},

			compareDeltaClass(valA, valB, higherIsBetter) {
				const diff = Number(valB || 0) - Number(valA || 0);
				if (Math.abs(diff) < 0.05) return 'text-slate-400';
				const good = higherIsBetter ? diff > 0 : diff < 0;
				return good ? 'text-emerald-300 font-bold' : 'text-rose-300 font-semibold';
			},

			mountComparedFit(which) {
				if (!this.compareResult) return;
				const target = which === 'a' ? this.compareResult.fit_a : this.compareResult.fit_b;
				if (!target || !target.fit) return;
				this.fit = deepClone(target.fit);
				this.compareModalOpen = false;
				this.activeMode = 'wheel';
				this.runSimulate();
				this.notify('Mounted ' + (this.fit.name || this.fit.ship_name) + ' on Wheel');
			},

			openAutoFitModal() {
				if (this.waveSiteKey) {
					this.autoFitSiteKey = this.waveSiteKey;
				} else if (Array.isArray(this.pveSites) && this.pveSites.length > 0) {
					this.autoFitSiteKey = this.pveSites[0].key;
				}
				this.autoFitError = '';
				this.autoFitModalOpen = true;
			},

			async runAutoFit() {
				this.autoFitRunning = true;
				this.autoFitError = '';
				this.autoFitResult = null;
				try {
					const budgetISK = Math.max(1000000, Number(this.autoFitBudgetM || 50) * 1000000);
					const res = await fetch('/tactical/api/auto-fit', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({
							site_key: this.autoFitSiteKey || 'hs_anomaly',
							budget_isk: budgetISK,
							skill_profile: (this.fit && this.fit.skill_profile) || 'all_4',
							target_preset: (this.fit && this.fit.target_preset) || '',
						}),
					});
					const data = await res.json();
					if (!res.ok) {
						this.autoFitError = data.error || 'Failed to build & test PvE fit';
						return;
					}
					this.autoFitResult = data;
				} catch (_) {
					this.autoFitError = 'Network error running AI Auto-Fit';
				} finally {
					this.autoFitRunning = false;
				}
			},

			mountAutoFitResult() {
				if (!this.autoFitResult || !this.autoFitResult.fit_sim || !this.autoFitResult.fit_sim.fit) return;
				this.fit = deepClone(this.autoFitResult.fit_sim.fit);
				this.sim = this.autoFitResult.fit_sim;
				if (this.autoFitResult.wave_sim) {
					this.waveResult = this.autoFitResult.wave_sim;
					this.waveScenarioKey = this.autoFitSiteKey;
					this.waveStale = false;
				}
				this.autoFitModalOpen = false;
				this.activeMode = 'wheel';
				this.notify('Mounted verified fit: ' + (this.fit.name || this.fit.ship_name));
			},

			adjustFleetCount(key, delta) {
				const cur = Number(this.fleetCounts[key] || 0);
				this.fleetCounts[key] = Math.max(0, Math.min(20, cur + delta));
			},

			fleetSummary() {
				let totalShips = 0;
				let totalISK = 0;
				let totalEHP = 0;
				let totalDPS = 0;
				const multibuyLines = [];
				for (const sf of this.savedFittings) {
					const n = Number(this.fleetCounts['saved:' + sf.id] || 0);
					if (n <= 0) continue;
					totalShips += n;
					totalISK += (sf.estimated_cost_isk || 0) * n;
					totalEHP += (sf.ehp || 0) * n;
					totalDPS += (sf.dps || 0) * n;
					multibuyLines.push(sf.ship_name + ' x' + n);
				}
				return { totalShips, totalISK, totalEHP, totalDPS, multibuy: multibuyLines.join('\n') };
			},

			// =================================================================
			// Batch 6: Hover Ghost Preview & Abyssal Weather / Implants Modifiers
			// =================================================================
			startGhostPreview(mod) {
				if (!mod || !mod.type_id || this.activeSlotFilter === 'drone' || this.activeSlotFilter === 'charge') return;
				this.hoverModule = mod;
				if (this.ghostTimer) clearTimeout(this.ghostTimer);
				const seq = ++this.ghostSeq;
				this.ghostTimer = setTimeout(async () => {
					const kind = (this.selectedSlot && this.selectedSlot.kind) || this.activeSlotFilter || 'high';
					const maxCount = this.slotCounts()[kind] || 0;
					if (maxCount <= 0) return;
					let idx = (this.selectedSlot && this.selectedSlot.kind === kind) ? this.selectedSlot.index : -1;
					if (idx < 0) {
						for (let i = 0; i < maxCount; i++) {
							if (!this.getModuleAt(kind, i)) { idx = i; break; }
						}
					}
					if (idx < 0) idx = maxCount - 1;

					const cloned = JSON.parse(JSON.stringify(this.fit));
					cloned.modules = (cloned.modules || []).filter((m) => !(m.slot_kind === kind && m.slot_index === idx));
					cloned.modules.push({
						slot_kind: kind,
						slot_index: idx,
						type_id: mod.type_id,
						name: mod.name,
						state: kind === 'rig' ? 'passive' : 'active',
					});
					try {
						const res = await fetch('/tactical/api/simulate', {
							method: 'POST',
							headers: { 'Content-Type': 'application/json' },
							body: JSON.stringify(cloned),
						});
						const data = await res.json();
						if (res.ok && seq === this.ghostSeq) {
							this.ghostSim = data;
							this.ghostSlotKey = kind + '-' + idx;
						}
					} catch (_) {}
				}, 180);
			},

			clearGhostPreview() {
				this.ghostSeq++;
				if (this.ghostTimer) clearTimeout(this.ghostTimer);
				this.hoverModule = null;
				this.ghostSim = null;
				this.ghostSlotKey = '';
			},

			ghostDeltas() {
				if (!this.ghostSim || !this.sim) return null;
				return {
					name: (this.hoverModule && this.hoverModule.name) || 'Module Preview',
					ehp: Math.round(this.ghostSim.total_ehp - this.sim.total_ehp),
					dps: Math.round((this.ghostSim.offense.total_dps - this.sim.offense.total_dps) * 10) / 10,
					cpu: Math.round((this.ghostSim.cpu.used - this.sim.cpu.used) * 10) / 10,
					pg: Math.round((this.ghostSim.powergrid.used - this.sim.powergrid.used) * 10) / 10,
					overloaded: !!(this.ghostSim.cpu.overloaded || this.ghostSim.powergrid.overloaded || this.ghostSim.calibration.overloaded),
				};
			},

			setAbyssalWeather(w) {
				this.fit.abyssal_weather = (this.fit.abyssal_weather === w) ? '' : w;
				this.runSimulate();
			},

			toggleImplant(key) {
				const list = Array.isArray(this.fit.implants) ? [...this.fit.implants] : [];
				const idx = list.indexOf(key);
				if (idx >= 0) list.splice(idx, 1);
				else list.push(key);
				this.fit.implants = list;
				this.runSimulate();
			},

			hasImplant(key) {
				return Array.isArray(this.fit.implants) && this.fit.implants.includes(key);
			},

			async openItemInfo(typeID, sourceItem) {
				if (!typeID) return;
				this.infoModalOpen = true;
				this.infoLoading = true;
				this.infoError = '';
				this.infoData = null;
				this.infoTab = 'attributes';
				this.infoSourceItem = sourceItem || null;
				try {
					const res = await fetch('/tactical/api/item-info?id=' + encodeURIComponent(String(typeID)));
					const data = await res.json();
					if (!res.ok) {
						this.infoError = data.error || 'Failed to load item specifications';
						return;
					}
					this.infoData = data;
				} catch (_) {
					this.infoError = 'Network error loading item specifications';
				} finally {
					this.infoLoading = false;
				}
			},
		};
	};
})();
