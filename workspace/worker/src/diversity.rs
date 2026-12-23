//! F9 Jaccard distance over `(place, day)` assignment pairs (SPEC_CORE §4-F9).

use std::collections::HashSet;

use crate::contract::Plan;

const EPS: f64 = 1e-9;

/// `(place_id, day)` pairs of one plan, the unit F9 compares.
pub type AssignmentPairs = HashSet<(String, u32)>;

pub fn assignment_pairs(plan: &Plan) -> AssignmentPairs {
    plan.days
        .iter()
        .flat_map(|day| {
            day.visits
                .iter()
                .map(|visit| (visit.place_id.clone(), day.day))
                .collect::<HashSet<_>>()
        })
        .collect()
}

pub fn jaccard_distance_between(a: &AssignmentPairs, b: &AssignmentPairs) -> f64 {
    let union = a.union(b).count();
    if union == 0 {
        return 0.0;
    }
    1.0 - a.intersection(b).count() as f64 / union as f64
}

pub fn jaccard_distance(a: &Plan, b: &Plan) -> f64 {
    jaccard_distance_between(&assignment_pairs(a), &assignment_pairs(b))
}

pub fn is_diverse_from(
    pairs: &AssignmentPairs,
    kept: &[AssignmentPairs],
    min_diversity: f64,
) -> bool {
    kept.iter()
        .all(|other| jaccard_distance_between(pairs, other) >= min_diversity - EPS)
}

pub fn pair_diverse(a: &Plan, b: &Plan, min_diversity: f64) -> bool {
    jaccard_distance(a, b) >= min_diversity - EPS
}

pub fn pairwise_ok(plans: &[Plan], min_diversity: f64) -> bool {
    plans.iter().enumerate().all(|(i, a)| {
        plans[i + 1..]
            .iter()
            .all(|b| pair_diverse(a, b, min_diversity))
    })
}

pub fn min_pairwise_distance(plans: &[Plan]) -> f64 {
    let mut best: f64 = 1.0;
    for (i, a) in plans.iter().enumerate() {
        for b in &plans[i + 1..] {
            best = best.min(jaccard_distance(a, b));
        }
    }
    best
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::contract::{Objective, PlanDay, Visit};

    fn plan(day: u32, place_id: &str) -> Plan {
        Plan {
            days: vec![PlanDay {
                day,
                start_base: "base".into(),
                end_base: "base".into(),
                visits: vec![Visit {
                    place_id: place_id.into(),
                    offset: 0.0,
                    arrive: 0.0,
                    start: 0.0,
                    depart: 60.0,
                }],
            }],
            objective: Objective {
                l1: 0.0,
                l2: 0.0,
                mu: 0.0,
                nu: 0.0,
                money: 0.0,
                travel_minutes: 0.0,
                money_unit_vnd: 1000,
            },
        }
    }

    #[test]
    fn distance_uses_place_and_day_pairs() {
        assert_eq!(jaccard_distance(&plan(1, "a"), &plan(2, "a")), 1.0);
        assert_eq!(min_pairwise_distance(&[plan(1, "a"), plan(1, "b")]), 1.0);
        assert_eq!(min_pairwise_distance(&[plan(1, "a")]), 1.0);
    }

    #[test]
    fn empty_plans_have_zero_distance_from_each_other() {
        let mut a = plan(1, "a");
        a.days.clear();
        let b = a.clone();
        assert_eq!(jaccard_distance(&a, &b), 0.0);
        assert!(pairwise_ok(&[a, b], 0.0));
    }
}
