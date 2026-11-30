use pomra_crypto::{canonicalize_generic, parse_envelope, sign_generic, verify_generic};
use std::env;

fn main() {
    let mut args: Vec<String> = env::args().skip(1).collect();
    if args.is_empty() {
        eprintln!(
            "usage: pomra-crypto <sign|verify|canonicalize|parse> --secret S --body B --ts T [--sig SIG]"
        );
        std::process::exit(1);
    }
    let cmd = args.remove(0);
    let mut secret = String::new();
    let mut body = String::new();
    let mut ts = String::new();
    let mut sig = String::new();
    let mut i = 0;
    while i < args.len() {
        match args[i].as_str() {
            "--secret" => {
                secret = args.get(i + 1).cloned().unwrap_or_default();
                i += 2;
            }
            "--body" => {
                body = args.get(i + 1).cloned().unwrap_or_default();
                i += 2;
            }
            "--ts" => {
                ts = args.get(i + 1).cloned().unwrap_or_default();
                i += 2;
            }
            "--sig" => {
                sig = args.get(i + 1).cloned().unwrap_or_default();
                i += 2;
            }
            _ => i += 1,
        }
    }

    match cmd.as_str() {
        "parse" => match parse_envelope(&ts, body.as_bytes()) {
            Ok(env) => {
                println!("OK ts={} body_len={}", env.timestamp, env.raw_body.len());
            }
            Err(e) => {
                println!("ERR {e:?}");
                std::process::exit(2);
            }
        },
        "canonicalize" => match parse_envelope(&ts, body.as_bytes()) {
            Ok(env) => println!("{}", canonicalize_generic(&env)),
            Err(e) => {
                println!("ERR {e:?}");
                std::process::exit(2);
            }
        },
        "sign" => {
            let ts_i: i64 = ts.parse().unwrap_or(0);
            println!("{}", sign_generic(secret.as_bytes(), &body, ts_i));
        }
        "verify" => {
            let ts_i: i64 = ts.parse().unwrap_or(0);
            match verify_generic(secret.as_bytes(), &body, &sig, ts_i, ts_i, 300) {
                Ok(()) => println!("VALID"),
                Err(r) => {
                    println!("INVALID {r}");
                    std::process::exit(2);
                }
            }
        }
        _ => {
            eprintln!("unknown command");
            std::process::exit(1);
        }
    }
}
