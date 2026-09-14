# Travel App Feature Landscape and Product Focus

**Research date:** 2026-09-03  
**Scope:** consumer travel-planning products currently represented by first-party product, help, newsroom, pricing, or app-store pages.

## Executive recommendation

Build the **Fair Group Planner** first: collect each traveller's preferences and hard constraints, generate several independently checked itineraries, and show the trade-offs and per-member satisfaction behind each option.

Do **not** lead with a generic AI itinerary generator. That is already offered by Mindtrip, Layla, Wanderlog, Tripomatic, Tripadvisor, and Booking.com. The project's defensible advantage is the combination already present in SPIP: member-specific constraints, explicit fairness, diverse alternatives, solver-backed feasibility, and an independent checker.

A useful first release is narrow:

1. invite 2–6 travellers;
2. collect must-do, avoid, accessibility, budget, pace, and availability inputs per person;
3. generate three feasible, meaningfully different shared plans;
4. display travel time, cost, constraint status, and per-member satisfaction;
5. let the group choose or revise constraints and solve again.

Defer booking, payments, autonomous browsing, and a general travel chatbot. Incumbents have stronger inventory and distribution, while those additions do not validate the project's main differentiation.

## Competitive overview

Pricing is a public consumer snapshot, not a contractual quote; storefront and promotional prices can vary. “No AI found” or a missing capability means it was not found in the reviewed first-party material, not proof that no internal capability exists.

| Product | Main strength | AI planning | Group capability | Booking / on-trip capability | Public pricing snapshot | First-party sources |
| --- | --- | --- | --- | --- | --- | --- |
| **Mindtrip** | Multimodal inspiration, editable itinerary, maps, and receipt organization | Personalized conversational itineraries and recommendations | Real-time additions, comments, likes, group chat, and group-balanced suggestions | Partner-mediated flight, stay, restaurant, and experience search; mobile/offline companion | Consumer app advertised free | [Product](https://mindtrip.ai/), [iOS](https://apps.apple.com/us/app/mindtrip-ai-travel-companion/id6503107567) |
| **Layla** | AI travel agent spanning inspiration, planning, shopping, and human expert help | Day-by-day plans that update schedules, routes, and costs after edits | Itinerary sharing and group coordination are advertised; detailed consensus mechanics are not documented | Partner flight, hotel, train, car, and activity booking; live phone itinerary | Free tools; premium listed around US$49/year | [About](https://layla.ai/about), [FAQ](https://layla.ai/faq), [iOS](https://apps.apple.com/us/app/layla-ai-trip-planner/id6758730467) |
| **Wanderlog** | Broad all-in-one itinerary, map, reservations, budget, checklists, and route optimization | Itinerary generation, suggestions, destination Q&A, and route help | Real-time shared editing | Reservation import, offline plans, flight status, and external navigation handoff | Freemium; annual offers vary by storefront | [Product](https://wanderlog.com/), [AI planner](https://wanderlog.com/trip-planner-ai), [iOS](https://apps.apple.com/us/app/wanderlog-travel-planner/id1476732439) |
| **TripIt** | Reliable post-booking itinerary and confirmation organization | Narrow on-device extraction is listed; no broad generative destination planner is promoted | Sharing and automatic Inner Circle sharing, rather than group construction | Strong flight alerts, alternate-flight information, airport maps, and travel document storage | Free; Pro US$49/year | [Free](https://www.tripit.com/web/free), [Pro](https://www.tripit.com/web/pro), [Pricing](https://www.tripit.com/web/pro/pricing) |
| **Tripsy** | Apple-focused reservation, document, expense, route, and itinerary organizer | No explicit AI planner found | Shared planning with granular permissions for itinerary, documents, and expenses | Email import, offline access, flight alerts, weather, and external navigation handoff | Free; Pro listed at US$59/year | [Product](https://tripsy.app/), [Pro](https://tripsy.app/pro), [iOS](https://apps.apple.com/us/app/tripsy-travel-planner/id1429967544) |
| **Lambus** | Cross-platform joint trip workspace with routes, documents, lists, and expenses | An external connector lets ChatGPT, Claude, or Gemini operate trip data | Real-time joint stops, documents, lists, and expense settlement | Partner booking, flight status, gate reminders, weather, and offline mode | Free; Pro listed from US$24.49/year | [Product](https://www.lambus.com/product), [AI Connector](https://www.lambus.com/ai-connector), [Pro](https://www.lambus.com/pro) |
| **Tripomatic** | Strong editable day plans, place database, multimodal routing, and map tools | Conversational creation and modification of plans using app data | Shared trips with view/edit permissions | GetYourGuide handoff, weather, offline maps, walking navigation, and exports | Free; Premium listed at US$29.99/year | [AI planner](https://tripomatic.com/en/features/ai-trip-planner), [Collaboration](https://tripomatic.com/en/features/trip-collaboration), [Product](https://tripomatic.com/en) |
| **Google Maps / Travel** | Unmatched place discovery, shared lists, multimodal routing, live navigation, and flight search | Gemini-powered Ask Maps and experimental natural-language Flight Deals | Shared editable lists and group reactions/voting | Excellent on-trip navigation; flights usually complete with an airline or OTA | Free consumer tools | [Maps](https://www.google.com/maps/about/), [Shared lists](https://support.google.com/maps/answer/7280933), [Flights](https://support.google.com/travel/answer/2475306) |
| **Tripadvisor** | Review-grounded discovery across stays, dining, and experiences | Personalized day-by-day itinerary generator and review summaries | Generated plans can be saved, edited, and shared | Hotel and experience booking plus nearby recommendations | Free consumer app | [AI launch](https://tripadvisor.mediaroom.com/Tripadvisor-launches-AI-powered-travel-planning-product), [iOS](https://apps.apple.com/us/app/tripadvisor-plan-book-trips/id284876795) |
| **Booking.com** | Broad accommodation-led inventory and trip booking | AI Trip Planner, natural-language stay filters, property Q&A, and review summaries | Community advice, but no shared itinerary editor found | End-to-end stays, flights, cars, taxis, and attractions; booking management and support | Free app; transaction-funded | [AI features](https://news.booking.com/bookingcom-enhances-travel-planning-with-new-ai-powered-features--for-easier-smarter-decisions/), [iOS](https://apps.apple.com/us/app/booking-com-hotels-travel/id367003839) |
| **Expedia** | Broad transaction engine and unified booking itinerary | No currently advertised consumer AI planner found in the reviewed app listing; Romie was announced as an alpha | No current shared editor found | Flights, hotels, cars, activities, packages, changes, price tracking, and confirmations | Free app; transaction-funded | [iOS](https://apps.apple.com/us/app/expedia-hotels-flights-cars/id427916203), [Romie announcement](https://www.expediagroup.com/media/media-details/2024/Expedia-Introduces-New-Innovations-at-EXPLORE-to-Take-the-Stress-out-of-Travel/) |
| **Airbnb** | Stay-centered ecosystem of homes, experiences, and services | AI review/comparison summaries and support; no free-form whole-trip generator found | Shared wishlists with notes/voting and an announced shared itinerary | Booking, check-in details, experiences, services, and nearby places | Free app; transaction and service fees | [2026 release](https://news.airbnb.com/airbnb-2026-summer-release/), [2024 collaboration release](https://news.airbnb.com/airbnb-2024-summer-release/), [Fees](https://www.airbnb.com/help/article/1857) |

## What the market says

### Crowded or incumbent-owned

- **Generic AI itinerary generation:** already common and increasingly a table-stakes interface.
- **Place discovery and navigation:** Google Maps has a structural data and distribution advantage.
- **Booking marketplace:** Booking.com, Expedia, Airbnb, and Tripadvisor own inventory relationships, support, and trust.
- **Basic shared editing:** Mindtrip, Wanderlog, Tripsy, Lambus, Tripomatic, and Google already support variants.
- **Reservation organization:** TripIt, Tripsy, Wanderlog, Lambus, and Expedia are mature here.

### Less visibly solved in reviewed products

These are market inferences from public feature sets, not claims about undisclosed systems:

1. **Explicit group preference reconciliation:** products let people edit, comment, or vote, but rarely expose who benefits, who compromises, or how a final plan balances the party.
2. **Auditable feasibility:** products may describe routes as optimized, but public materials rarely expose a constraint certificate for hours, travel time, budget, accessibility, mandatory stops, and incompatibilities.
3. **Diverse, justified alternatives:** most planners produce or edit one plan; few explain the utility cost of choosing a materially different option.
4. **Closed-loop replanning:** planning, reservation monitoring, navigation, and disruption response are usually split across products.
5. **Conflict explanation:** when all requests cannot fit, public products rarely identify a small conflicting set of constraints and ask the group which one to relax.

## Prioritized feature opportunities

Scoring uses **user value 40%**, **differentiation 35%**, and **buildability 25%**. Buildability is scored higher when the current SPIP solver/checker already provides the difficult core. Scores are directional product judgments, not measured demand; validate them with user interviews and task tests before scaling implementation.

| Rank | Feature opportunity | User value | Differentiation | Buildability | Weighted score / 5 | Why focus or defer |
| ---: | --- | ---: | ---: | ---: | ---: | --- |
| **1** | **Constraint-certified shared trip planner** | 5 | 5 | 5 | **5.00** | Directly uses SPIP's strongest assets: hard constraints, optimization, alternatives, and independent checking. Make this the flagship rather than a generic chatbot. |
| **2** | **Group preference and fairness room** | 5 | 5 | 4 | **4.75** | Turns collaboration into defensible group decision support: private inputs, must-haves, vetoes, per-member satisfaction, and visible compromises. |
| **3** | **Disruption-aware one-click replan** | 5 | 4 | 2 | **3.90** | High on-trip value and a natural solver use, but live data, inventory state, and notification reliability make it expensive. Add after the static planning loop works. |
| **4** | **Inspiration-to-feasible-plan importer** | 4 | 3 | 4 | **3.65** | Parse links, screenshots, or saved places into candidate POIs, then validate them through the solver. Useful acquisition surface, but Mindtrip already covers broad multimodal import. |
| **5** | **Cross-provider reservation inbox and trip wallet** | 4 | 3 | 3 | **3.40** | Gives the planner confirmed times/locations and creates the bridge to replanning. Email parsing and privacy are manageable; full booking ownership is not required. |

### Lower-priority ideas

| Feature | Reason not to lead with it |
| --- | --- |
| Expense splitting | Valuable but already present in Wanderlog, Tripsy, and Lambus; little connection to the research moat. |
| Travel journal / automatic memory book | Polarsteps owns a clear specialist position; weak fit with SPIP. |
| Creator guide marketplace | Requires supply acquisition and moderation before the planner becomes better. |
| Native booking and payments | Partner, compliance, support, refund, and inventory burden; incumbents dominate. |
| General-purpose AI concierge | Easy to copy, hard to trust, and not differentiated without solver/checker grounding. |

## Recommended product sequence

### Phase 1 — prove the wedge

Ship one end-to-end **Fair Group Planner** flow: group intake → validated solver instance → three checked alternatives → trade-off comparison → group selection/refinement. The LLM may translate conversation into structured inputs and explain solver output; it must not invent or silently repair the final itinerary.

#### Measurable release criteria

- 100% of shown plans pass the independent checker;
- every hard preference is labeled as user-stated, UI-selected, or inferred;
- users can see per-member satisfaction and the reason a plan differs from alternatives;
- a group can revise one constraint and receive checked alternatives again;
- in a task test, at least 70% of target groups select a plan without using an external spreadsheet or group chat.

### Phase 2 — make it useful after planning

Add reservation import and a lightweight trip wallet so confirmed times become solver constraints. Then add manual “something changed” replanning before investing in live disruption feeds.

### Phase 3 — add live operations selectively

Integrate one reliable data source at a time—opening hours or flight status first—and measure whether automatic alerts and replans improve task completion. Do not promise live feasibility when source data is stale; display `data_as_of`.

## Decision

Focus on **trip planning as a constraint-certified group decision product**, not trip planning as generic itinerary text generation. The next feature adjacent to the planner should be the **group preference and fairness room**; it strengthens the same moat and needs no booking inventory. Reservation import and live replanning follow only after users reliably complete the core group-planning loop.
