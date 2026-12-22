//! `harmotrek-worker --config /config/worker/config.yaml [--once]`.
//!
//! `--once` takes and answers one job (the smoke script and local checks); without it the
//! loop runs until SIGINT/SIGTERM.

use harmotrek_worker::config::Config;
use harmotrek_worker::queue::Queue;
use harmotrek_worker::worker;
use tracing_subscriber::EnvFilter;

#[tokio::main]
async fn main() -> std::process::ExitCode {
    tracing_subscriber::fmt()
        .with_env_filter(EnvFilter::try_from_default_env().unwrap_or_else(|_| "info".into()))
        .init();

    let mut args = std::env::args().skip(1);
    let mut config_path = "config.yaml".to_string();
    let mut once = false;
    while let Some(flag) = args.next() {
        match flag.as_str() {
            "--config" => match args.next() {
                Some(path) => config_path = path,
                None => return usage(),
            },
            "--once" => once = true,
            _ => {
                eprintln!("unknown flag {flag}");
                return usage();
            }
        }
    }
    let mut config = match Config::load(&config_path) {
        Ok(config) => config,
        Err(error) => {
            eprintln!("config: {error}");
            return std::process::ExitCode::FAILURE;
        }
    };
    if let Ok(url) = std::env::var("RUST_WORKER_REDIS_URL") {
        config.redis_url = url;
    }
    let queue = match Queue::connect(&config.redis_url, config.queue.clone()).await {
        Ok(queue) => queue,
        Err(error) => {
            eprintln!("{error}");
            return std::process::ExitCode::FAILURE;
        }
    };

    if once {
        return match queue.reserve().await {
            Ok(Some(leased)) => {
                worker::process(&queue, &config, &leased).await;
                std::process::ExitCode::SUCCESS
            }
            Ok(None) => {
                println!("no job waiting");
                std::process::ExitCode::SUCCESS
            }
            Err(error) => {
                eprintln!("{error}");
                std::process::ExitCode::FAILURE
            }
        };
    }

    worker::run(config, queue, async {
        #[cfg(unix)]
        {
            use tokio::signal::unix::{SignalKind, signal};
            let mut terminate = signal(SignalKind::terminate()).expect("install SIGTERM handler");
            tokio::select! {
                _ = tokio::signal::ctrl_c() => {}
                _ = terminate.recv() => {}
            }
        }
        #[cfg(not(unix))]
        {
            let _ = tokio::signal::ctrl_c().await;
        }
    })
    .await;
    std::process::ExitCode::SUCCESS
}

fn usage() -> std::process::ExitCode {
    eprintln!("usage: harmotrek-worker --config <config.yaml> [--once]");
    std::process::ExitCode::from(2)
}
