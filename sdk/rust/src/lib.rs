//! Yomifi for Rust: a client for the public read API (no key) and the index maths the site runs. A level is the units
//! each leg holds this week times its price, added up; a plan splits margin times leverage by the live weights and
//! rounds every leg down to its market's lot.
use serde::Deserialize;
use std::collections::HashMap;

pub fn default_base() -> String { std::env::var("YOMIFI_API").unwrap_or_else(|_| "https://yomifi.fun".into()) }

#[derive(Debug, Clone, Deserialize, Default)]
pub struct Leg { pub s: String, #[serde(default)] pub name: String, #[serde(default)] pub px: f64, #[serde(default)] pub units: f64, #[serde(default)] pub w: f64, pub ch24: Option<f64>, #[serde(default)] pub out: bool }

#[derive(Debug, Clone, Deserialize)]
pub struct Spec { pub lot: String, #[serde(default)] pub min: f64, #[serde(rename = "maxLev", default)] pub max_lev: f64 }

#[derive(Debug, Clone, Deserialize)]
pub struct Story { pub key: String, pub name: String, pub level: Option<f64>, pub ch24: Option<f64>, pub ch7: Option<f64>, pub legs: Vec<Leg>, #[serde(default)] pub specs: HashMap<String, Option<Spec>> }

#[derive(Debug, Clone, Deserialize)]
pub struct Board { pub at: i64, pub stories: Vec<Story> }

#[derive(Debug, Clone, Deserialize)]
pub struct Read { pub text: Option<String>, pub model: Option<String>, #[serde(default)] pub ms: u64, pub reason: Option<String> }

pub struct Client { pub base: String }

impl Client {
    pub fn new() -> Self { Client { base: default_base().trim_end_matches('/').to_string() } }
    fn get<T: for<'de> Deserialize<'de>>(&self, path: &str, q: &[(&str, &str)]) -> Result<T, String> {
        let mut req = ureq::get(&format!("{}/api/{}", self.base, path)).set("accept", "application/json");
        for (k, v) in q { req = req.query(k, v); }
        req.call().map_err(|e| e.to_string())?.into_json::<T>().map_err(|e| e.to_string())
    }
    /// Every story, live.
    pub fn board(&self) -> Result<Board, String> { self.get("stories", &[]) }
    /// One story with each leg's order specs.
    pub fn story(&self, key: &str) -> Result<Story, String> { self.get("stories", &[("op", "story"), ("key", key)]) }
    /// The engine's two sentence read of the day, written by the connected model.
    pub fn read(&self) -> Result<Read, String> { self.get("read", &[]) }
}

impl Default for Client { fn default() -> Self { Self::new() } }

/// Units times price over the legs in this week.
pub fn level_of(legs: &[Leg]) -> f64 { legs.iter().filter(|l| !l.out).map(|l| l.units * l.px).sum() }

/// The middle of mark, mid and oracle.
pub fn median3(a: f64, b: f64, c: f64) -> f64 {
    let mut v: Vec<f64> = [a, b, c].into_iter().filter(|x| *x > 0.0).collect();
    if v.is_empty() { return f64::NAN; }
    v.sort_by(|x, y| x.partial_cmp(y).unwrap());
    v[(v.len() - 1) / 2]
}

/// Rounds an amount down to the market's lot, formatted with the lot's decimals.
pub fn to_lot(amount: f64, lot: &str) -> String {
    let step: f64 = lot.parse().unwrap_or(0.0);
    if step <= 0.0 || amount <= 0.0 { return "0".into(); }
    let dec = lot.split('.').nth(1).map(|d| d.len()).unwrap_or(0);
    format!("{:.*}", dec, (amount / step + 1e-9).floor() * step)
}

#[derive(Debug, Clone)]
pub struct Order { pub symbol: String, pub side: String, pub amount: String, pub usd: f64 }

/// The orders a story ticket sends on one side, and any leg under its market's smallest order.
pub fn plan(s: &Story, side: &str, margin: f64, lev: f64) -> (Vec<Order>, f64, Vec<String>) {
    let (mut orders, mut problems, mut notional) = (vec![], vec![], 0.0);
    for l in s.legs.iter().filter(|l| !l.out && l.w > 0.0 && l.px > 0.0) {
        let (lot, min) = match s.specs.get(&l.s) { Some(Some(sp)) => (sp.lot.clone(), sp.min), _ => ("0.0001".into(), 0.0) };
        let amount = to_lot(margin * lev * l.w / l.px, &lot);
        let real = amount.parse::<f64>().unwrap_or(0.0) * l.px;
        if real < min { problems.push(format!("{} would be ${:.2}; the smallest order there is ${}", l.s, real, min)); }
        notional += real;
        orders.push(Order { symbol: l.s.clone(), side: side.into(), amount, usd: real });
    }
    (orders, notional, problems)
}

#[cfg(test)]
mod tests {
    use super::*;
    fn leg(s: &str, px: f64, w: f64) -> Leg { Leg { s: s.into(), px, w, ..Default::default() } }
    #[test] fn level() { let l = vec![Leg { units: 2.0, px: 10.0, ..Default::default() }, Leg { units: 4.0, px: 5.0, ..Default::default() }]; assert_eq!(level_of(&l), 40.0); }
    #[test] fn median() { assert_eq!(median3(101.0, 99.0, 100.0), 100.0); }
    #[test] fn lot() { assert_eq!(to_lot(1.23456, "0.01"), "1.23"); assert_eq!(to_lot(7.9, "1"), "7"); }
    #[test] fn plans() {
        let mut specs = HashMap::new();
        specs.insert("A".to_string(), Some(Spec { lot: "0.1".into(), min: 10.0, max_lev: 5.0 }));
        specs.insert("B".to_string(), Some(Spec { lot: "1".into(), min: 60.0, max_lev: 5.0 }));
        let s = Story { key: "x".into(), name: "X".into(), level: Some(100.0), ch24: None, ch7: None, legs: vec![leg("A", 10.0, 0.5), leg("B", 2.0, 0.5)], specs };
        let (o, _, p) = plan(&s, "long", 50.0, 2.0);
        assert_eq!(o[0].amount, "5.0"); assert_eq!(o[1].amount, "25"); assert_eq!(p.len(), 1);
    }
}
