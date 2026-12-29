# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Groups of friends or companions in Vietnam who organise their own trips. Trưởng nhóm, Phó nhóm and ordinary members matter equally: everyone declares their own requirements, discusses, and follows the itinerary.

Secondary: people planning alone, visitors reading public reference trips, and two kinds of administrators (System Admin, Business Admin).

## Product Purpose

HarmoTrek takes a group from an idea to a finished trip: create the trip and invite people, collect each person's requirements, suggest itinerary options, agree on one, follow it during the trip, and settle shared expenses.

## Positioning

Itineraries are verified. A solver builds each option and an independent check validates it against the exact inputs before it is shown as a valid itinerary. The AI interprets requests; it never decides the itinerary itself.

## Operating Context

- One trip screen holds the itinerary, map, declarations, expenses, members and the group conversation.
- Each member also has a private conversation with HarmoTrek AI.
- Members use it before the trip to plan and during the trip to follow the schedule and propose changes.

## Capabilities and Constraints

- Screens must match the use cases in `report/Sections/phu-luc-use-case.tex`.
- Use the terms in `CONTEXT.md` (chuyến đi, nhóm, phương án, giữ, chốt, khai báo) and avoid the words it rules out.
- Poll results are advisory. Only the Trưởng nhóm chốt a phương án or applies an adjustment.
- "Gợi ý phương án" is available only once every member has confirmed their khai báo. The buttons enforce this; the use case and the server do not state it yet.
- Personal requirements are private unless their owner shares a field.
- HarmoTrek records expenses and creates VietQR codes. It does not hold money.
- Some features still run on mock data in the web app.
- Responsive web comes first: desktop and phone browsers. A separate mobile app is deferred.

## Brand Commitments

- Keep the HarmoTrek name, logo and the existing interface identity.
- Interface copy is natural Vietnamese: short, clear and complete. Leave out redundant helper notes and clipped fragments.
- Where personal data is involved, link to the relevant section of the legal pages.

## Evidence on Hand

- Legal pages: `workspace/frontend/public/legal/`
- Existing interface and design system page: `workspace/frontend/src/app/design-system/page.tsx`
- Screen designs: `workspace/UI design/`
- No confirmed testimonials, usage figures or press. Do not invent any.

## Product Principles

1. Show why an itinerary can be trusted, including where place data comes from and what is unverified.
2. Weigh every member's needs; one person's preferences do not override the group.
3. Keep private information private, and let its owner decide what to share.
4. The system suggests and people decide.

## Accessibility & Inclusion

Set by the report's non-functional requirements:

- Important states carry a text label or an icon, not colour alone (NFR-20).
- On small screens, buttons and touch areas are large enough and spaced so people hit the right one without zooming (NFR-19).
- All content and actions work in a phone browser (NFR-21).
- Work that takes longer than 10 seconds shows which stage it is in (NFR-15).
