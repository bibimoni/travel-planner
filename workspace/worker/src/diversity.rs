//! F9: two plans are different when their sets of places are far enough apart (Jaccard) and
//! each visits a place the other does not. The day, the order and the base do not count.

use std::collections::HashSet;
use std::hash::Hash;

use crate::contract::Plan;

const EPS: f64 = 1e-9;

/// Place ids one plan visits, the unit F9 compares.
pub fn place_set(plan: &Plan) -> HashSet<&str> {
    plan.days
        .iter()
        .flat_map(|day| day.visits.iter().map(|visit| visit.place_id.as_str()))
        .collect()
}

fn jaccard<T: Eq + Hash>(a: &HashSet<T>, b: &HashSet<T>) -> f64 {
    let union = a.union(b).count();
    if union == 0 {
        return 0.0;
    }
    1.0 - a.intersection(b).count() as f64 / union as f64
}

pub fn jaccard_distance(a: &Plan, b: &Plan) -> f64 {
    jaccard(&place_set(a), &place_set(b))
}

/// The whole F9 rule for one pair of place sets.
pub fn different<T: Eq + Hash>(a: &HashSet<T>, b: &HashSet<T>, min_diversity: f64) -> bool {
    !a.is_subset(b) && !b.is_subset(a) && jaccard(a, b) >= min_diversity - EPS
}

pub fn pair_diverse(a: &Plan, b: &Plan, min_diversity: f64) -> bool {
    different(&place_set(a), &place_set(b), min_diversity)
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
    use crate::contract::{Leg, Objective, PlanDay, Visit};

    /// One slice of place ids per day.
    fn plan(days: &[&[&str]]) -> Plan {
        Plan {
            days: days
                .iter()
                .enumerate()
                .map(|(index, places)| PlanDay {
                    day: index as u32 + 1,
                    start_base: "base".into(),
                    end_base: "base".into(),
                    return_travel: Leg::default(),
                    visits: places
                        .iter()
                        .map(|id| Visit {
                            place_id: (*id).into(),
                            offset: 0.0,
                            arrive: 0.0,
                            start: 0.0,
                            depart: 60.0,
                            travel: Leg::default(),
                        })
                        .collect(),
                })
                .collect(),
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
    fn the_same_places_on_other_days_or_in_another_order_are_the_same_plan() {
        let a = plan(&[&["a", "b"], &["c"]]);
        assert!(!pair_diverse(&a, &plan(&[&["c"], &["a", "b"]]), 0.0));
        assert!(!pair_diverse(&a, &plan(&[&["b", "a"], &["c"]]), 0.0));
        assert_eq!(jaccard_distance(&a, &plan(&[&["c"], &["b", "a"]])), 0.0);
    }

    #[test]
    fn a_plan_minus_or_plus_one_stop_is_not_different() {
        let a = plan(&[&["a", "b", "c"]]);
        let less = plan(&[&["a", "b"]]);
        assert!(!pair_diverse(&a, &less, 0.05));
        assert!(!pair_diverse(&less, &a, 0.05));
        assert!(!pair_diverse(&a, &plan(&[&[]]), 0.05));
    }

    #[test]
    fn one_exchanged_place_is_different_until_the_floor_asks_for_more() {
        let a = plan(&[&["a", "b", "c"]]);
        let swapped = plan(&[&["a", "b", "d"]]);
        assert_eq!(jaccard_distance(&a, &swapped), 0.5);
        assert!(pair_diverse(&a, &swapped, 0.5));
        assert!(!pair_diverse(&a, &swapped, 0.51));
        assert!(pairwise_ok(&[a, swapped, plan(&[&["b", "c", "d"]])], 0.5));
    }

    #[test]
    fn empty_plans_are_not_different_from_each_other() {
        let empty = plan(&[&[]]);
        assert_eq!(jaccard_distance(&empty, &empty), 0.0);
        assert!(!pairwise_ok(&[empty.clone(), empty], 0.0));
        assert_eq!(min_pairwise_distance(&[plan(&[&["a"]])]), 1.0);
    }
}
