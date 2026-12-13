//! yomifi board | yomifi story <key> | yomifi plan <key> <long|short> <margin> <leverage> | yomifi read
use yomifi::{plan, Client};

fn pct(v: Option<f64>) -> String { v.map(|x| format!("{:+6.2}%", x)).unwrap_or_else(|| "   —   ".into()) }

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let arg = |i: usize, d: &str| args.get(i).cloned().unwrap_or_else(|| d.to_string());
    let c = Client::new();
    let run = || -> Result<(), String> {
        match arg(0, "board").as_str() {
            "board" => for s in c.board()?.stories { println!("{:<14} {:>7.2} {} 24h {} 7d", s.name, s.level.unwrap_or(0.0), pct(s.ch24), pct(s.ch7)); },
            "story" => { let s = c.story(&arg(1, "agents"))?; println!("{}  {:.3}  {} 24h", s.name, s.level.unwrap_or(0.0), pct(s.ch24)); for l in &s.legs { println!("  {:<9} {:>5.1}%  {}", l.s, l.w * 100.0, l.px); } }
            "plan" => {
                let s = c.story(&arg(1, "agents"))?;
                let (orders, notional, problems) = plan(&s, &arg(2, "long"), arg(3, "100").parse().unwrap_or(100.0), arg(4, "2").parse().unwrap_or(2.0));
                for o in orders { println!("  {} {:>12} {:<9} ${:.2}", o.side, o.amount, o.symbol, o.usd); }
                println!("  position ${:.2}, taker fees ${:.2}", notional, notional * 0.0004);
                for p in problems { println!("  {}", p); }
            }
            "read" => { let r = c.read()?; match r.text { Some(t) => println!("{}\n  written by {} in {:.1} s", t, r.model.unwrap_or_default(), r.ms as f64 / 1000.0), None => println!("no model answered: {}", r.reason.unwrap_or_default()) } }
            _ => println!("yomifi board | story <key> | plan <key> <long|short> <margin> <leverage> | read"),
        }
        Ok(())
    };
    if let Err(e) = run() { eprintln!("{}", e); std::process::exit(1); }
}
