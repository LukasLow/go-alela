// Fixed-frame loopback control, not an HTTP parser.
#![forbid(unsafe_code)]
use std::io::{self, Read, Write};
use std::net::{TcpListener, TcpStream};
use std::time::Duration;

fn replay(mut conn: TcpStream) -> io::Result<()> {
    conn.set_nodelay(true)?;
    conn.set_read_timeout(Some(Duration::from_secs(5)))?;
    conn.set_write_timeout(Some(Duration::from_secs(5)))?;
    let request = include_bytes!("request.bin");
    let mut buf = [0; include_bytes!("request.bin").len()];
    loop {
        conn.read_exact(&mut buf)?;
        if &buf != request {
            return Ok(());
        }
        conn.write_all(include_bytes!("response.bin"))?;
    }
}

fn main() -> io::Result<()> {
    for conn in TcpListener::bind("127.0.0.1:8093")?.incoming() {
        let conn = conn?;
        std::thread::spawn(move || {
            let _ = replay(conn);
        });
    }
    Ok(())
}
