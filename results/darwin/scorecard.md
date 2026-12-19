# slipcatch scorecard

Lab slipcatch 0.1.0-dev on darwin/arm64. Seed 1, at most 20 slips per case, slip list sha256:92cd472a0fd0586fd4f534398b6c679b80d96147b4d41cbd3b6cb6ddd9db0a9e.
Rules: places v1, suggestions v1, s7 v1, j1 v1.

Each share is k of n, the percent, and a 95% Wilson interval. Slips that could not tell (?) and
scores that do not apply (n-a) are left out of n. "Refused" means the exit status differs from
the control run's. "Named or placed near the slip" counts an argument slip whose slipped word
is in the head, and a file slip whose reported place is in the head and within 1 line of the
slip; places more than 1 line away are counted apart as "placed far".

## Headline (mechanical)

| Tool | Version | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Placed far | Fix passes (S5) |
|---|---|---|---|---|---|---|---|---|
| awk | awk version 20200816 | 20 | 0 | 16/20, 80.0% (58.4–91.9) | 16/16, 100.0% (80.6–100.0) | 2/15, 13.3% (3.7–37.9) | 11 | 0/16, 0.0% (0.0–19.4) |
| bash | GNU bash, version 3.2.57(1)-release (arm64-apple-darwin26) | 20 | 0 | 6/20, 30.0% (14.5–51.9) | 6/6, 100.0% (61.0–100.0) | 4/6, 66.7% (30.0–90.3) | 2 | 0/6, 0.0% (0.0–39.0) |
| clang | Apple clang version 21.0.0 (clang-2100.5.3.3) | 20 | 0 | 17/20, 85.0% (64.0–94.8) | 17/17, 100.0% (81.6–100.0) | 17/17, 100.0% (81.6–100.0) | 0 | 3/17, 17.6% (6.2–41.0) |
| curl | curl 8.7.1 (x86_64-apple-darwin26.0) libcurl/8.7.1 (SecureTransport) LibreSSL/3.3.6 zlib/1.2.12 nghttp2/1.69.0 | 40 | 0 | 25/40, 62.5% (47.0–75.8) | 25/25, 100.0% (86.7–100.0) | 18/24, 75.0% (55.1–88.0) | 0 | 0/25, 0.0% (0.0–13.3) |
| dash | dash | 20 | 0 | 10/20, 50.0% (29.9–70.1) | 10/10, 100.0% (72.2–100.0) | 0/10, 0.0% (0.0–27.8) | 0 | 0/10, 0.0% (0.0–27.8) |
| git | git version 2.54.0 (Apple Git-157) | 62 | 0 | 47/62, 75.8% (63.8–84.8) | 47/47, 100.0% (92.4–100.0) | 40/45, 88.9% (76.5–95.2) | 3 | 9/47, 19.1% (10.4–32.5) |
| go | go version go1.27.0 darwin/arm64 | 27 | 0 | 24/27, 88.9% (71.9–96.1) | 24/24, 100.0% (86.2–100.0) | 23/24, 95.8% (79.8–99.3) | 0 | 5/24, 20.8% (9.2–40.5) |
| gofmt | go version go1.27.0 darwin/arm64 | 20 | 0 | 16/20, 80.0% (58.4–91.9) | 16/16, 100.0% (80.6–100.0) | 15/16, 93.8% (71.7–98.9) | 1 | 1/16, 6.3% (1.1–28.3) |
| jq | jq-1.7.1-apple | 73 | 0 | 67/73, 91.8% (83.2–96.2) | 67/67, 100.0% (94.6–100.0) | 57/67, 85.1% (74.7–91.7) | 6 | 0/67, 0.0% (0.0–5.4) |
| make | GNU Make 3.81 | 20 | 0 | 4/20, 20.0% (8.1–41.6) | 4/4, 100.0% (51.0–100.0) | 3/4, 75.0% (30.1–95.4) | 0 | 0/4, 0.0% (0.0–49.0) |
| node | v22.22.3 | 40 | 0 | 35/40, 87.5% (73.9–94.5) | 35/35, 100.0% (90.1–100.0) | 34/35, 97.1% (85.5–99.5) | 1 | 4/35, 11.4% (4.5–26.0) |
| openssl | LibreSSL 3.3.6 | 12 | 0 | 11/12, 91.7% (64.6–98.5) | 11/11, 100.0% (74.1–100.0) | 11/11, 100.0% (74.1–100.0) | 0 | 0/11, 0.0% (0.0–25.9) |
| perl | This is perl 5, version 34, subversion 1 (v5.34.1) built for darwin-thread-multi-2level | 20 | 0 | 18/20, 90.0% (69.9–97.2) | 18/18, 100.0% (82.4–100.0) | 18/18, 100.0% (82.4–100.0) | 0 | 0/18, 0.0% (0.0–17.6) |
| python3 | Python 3.9.6 | 40 | 0 | 38/40, 95.0% (83.5–98.6) | 38/38, 100.0% (90.8–100.0) | 35/38, 92.1% (79.2–97.3) | 1 | 2/38, 5.3% (1.5–17.3) |
| ruby | ruby 2.6.10p210 (2022-04-12 revision 67958) [universal.arm64e-darwin26] | 20 | 0 | 17/20, 85.0% (64.0–94.8) | 17/17, 100.0% (81.6–100.0) | 17/17, 100.0% (81.6–100.0) | 0 | 1/17, 5.9% (1.0–27.0) |
| sqlite3 | 3.54.0 2026-04-09 12:25:13 8fa8248e303219400c646a885e36dfc52eae33d83f4412e3f369b2be5373aapl (64-bit) | 20 | 0 | 20/20, 100.0% (83.9–100.0) | 20/20, 100.0% (83.9–100.0) | 10/20, 50.0% (29.9–70.1) | 9 | 0/20, 0.0% (0.0–16.1) |
| tar | bsdtar 3.5.3 - libarchive 3.7.4 zlib/1.2.12 liblzma/5.4.3 bz2lib/1.0.8 | 21 | 0 | 20/21, 95.2% (77.3–99.2) | 20/20, 100.0% (83.9–100.0) | 19/20, 95.0% (76.4–99.1) | 0 | 0/20, 0.0% (0.0–16.1) |

The n of each share: refused, slips that ran and could tell (S1 pass or fail); error on stderr, refused slips (S2 pass or fail); named or placed, refused slips that can be named or placed: every file slip, and argument slips with a word to name; fix passes, refused slips whose fix was judged (S5 pass or fail; a fix not run is ?).

## J1: the head says what to write (judged by rule)

Rule j1 v1, suggestions v1, places v1, not yet checked against human labels. Kept apart from the mechanical shares. J1's "places the slip" part counts a
place in the head at any distance from the slip, not only near it as the headline does.

| Tool | J1 passes (rule j1 v1, any distance) |
|---|---|
| awk | 0/16, 0.0% (0.0–19.4) |
| bash | 2/6, 33.3% (9.7–70.0) |
| clang | 10/17, 58.8% (36.0–78.4) |
| curl | 0/25, 0.0% (0.0–13.3) |
| dash | 2/10, 20.0% (5.7–51.0) |
| git | 12/47, 25.5% (15.3–39.5) |
| go | 13/24, 54.2% (35.1–72.1) |
| gofmt | 16/16, 100.0% (80.6–100.0) |
| jq | 3/67, 4.5% (1.5–12.4) |
| make | 0/4, 0.0% (0.0–49.0) |
| node | 8/35, 22.9% (12.1–39.0) |
| openssl | 3/11, 27.3% (9.7–56.6) |
| perl | 1/18, 5.6% (1.0–25.8) |
| python3 | 10/38, 26.3% (15.0–42.0) |
| ruby | 6/17, 35.3% (17.3–58.7) |
| sqlite3 | 1/20, 5.0% (0.9–23.6) |
| tar | 0/20, 0.0% (0.0–16.1) |

## awk by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| missing-value | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| swap | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | no data | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-close | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-open | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 1/2, 50.0% (9.5–90.5) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-separator | 4 | 0 | 3/4, 75.0% (30.1–95.4) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| drop-quote | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| swap-tokens | 8 | 0 | 5/8, 62.5% (30.6–86.3) | 5/5, 100.0% (56.6–100.0) | 1/5, 20.0% (3.6–62.4) | 0/5, 0.0% (0.0–43.4) | 0/5, 0.0% (0.0–43.4) |

awk, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 16 | 4 | 0 | 0 |
| S2 error on stderr | 16 | 0 | 4 | 0 |
| S3 names the slip | 13 | 2 | 5 | 0 |
| S4 place distance | 1 | 13 | 6 | 0 |
| S5 fix round trip | 0 | 16 | 4 | 0 |
| S6 quoted input verbatim | 0 | 0 | 20 | 0 |
| S7 last line agrees | 20 | 0 | 0 | 0 |
| S8 noise before the message | 15 | 1 | 4 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 0 | 16 | 4 | 0 |

## bash by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| drop-close | 2 | 0 | 1/2, 50.0% (9.5–90.5) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-open | 2 | 0 | 0/2, 0.0% (0.0–65.8) | no data | no data | no data | no data |
| drop-separator | 2 | 0 | 1/2, 50.0% (9.5–90.5) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-quote | 4 | 0 | 2/4, 50.0% (15.0–85.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 2/2, 100.0% (34.2–100.0) |
| swap-tokens | 10 | 0 | 2/10, 20.0% (5.7–51.0) | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |

bash, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 6 | 14 | 0 | 0 |
| S2 error on stderr | 6 | 0 | 14 | 0 |
| S3 names the slip | 6 | 0 | 14 | 0 |
| S4 place distance | 2 | 4 | 14 | 0 |
| S5 fix round trip | 0 | 6 | 14 | 0 |
| S6 quoted input verbatim | 0 | 0 | 20 | 0 |
| S7 last line agrees | 6 | 2 | 12 | 0 |
| S8 noise before the message | 6 | 0 | 14 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 2 | 4 | 14 | 0 |

## clang by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| swap | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| drop-close | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 2/3, 66.7% (20.8–93.9) | 2/3, 66.7% (20.8–93.9) |
| drop-open | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 1/3, 33.3% (6.1–79.2) |
| drop-separator | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) |
| swap-tokens | 12 | 0 | 10/12, 83.3% (55.2–95.3) | 10/10, 100.0% (72.2–100.0) | 10/10, 100.0% (72.2–100.0) | 0/10, 0.0% (0.0–27.8) | 6/10, 60.0% (31.3–83.2) |

clang, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 17 | 3 | 0 | 0 |
| S2 error on stderr | 17 | 0 | 3 | 0 |
| S3 names the slip | 17 | 0 | 3 | 0 |
| S4 place distance | 13 | 4 | 3 | 0 |
| S5 fix round trip | 3 | 14 | 3 | 0 |
| S6 quoted input verbatim | 17 | 0 | 3 | 0 |
| S7 last line agrees | 17 | 0 | 3 | 0 |
| S8 noise before the message | 17 | 0 | 3 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 10 | 7 | 3 | 0 |

## curl by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 16 | 0 | 16/16, 100.0% (80.6–100.0) | 16/16, 100.0% (80.6–100.0) | 16/16, 100.0% (80.6–100.0) | 0/16, 0.0% (0.0–19.4) | 0/16, 0.0% (0.0–19.4) |
| missing-value | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| missing-operand | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | no data | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| swap | 3 | 0 | 2/3, 66.7% (20.8–93.9) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-close | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| drop-open | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| drop-separator | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| drop-quote | 3 | 0 | 1/3, 33.3% (6.1–79.2) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| swap-tokens | 13 | 0 | 4/13, 30.8% (12.7–57.6) | 4/4, 100.0% (51.0–100.0) | 1/4, 25.0% (4.6–69.9) | 0/4, 0.0% (0.0–49.0) | 0/4, 0.0% (0.0–49.0) |

curl, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 25 | 15 | 0 | 0 |
| S2 error on stderr | 25 | 0 | 15 | 0 |
| S3 names the slip | 18 | 6 | 16 | 0 |
| S4 place distance | 1 | 4 | 35 | 0 |
| S5 fix round trip | 0 | 25 | 15 | 0 |
| S6 quoted input verbatim | 0 | 0 | 40 | 0 |
| S7 last line agrees | 39 | 0 | 1 | 0 |
| S8 noise before the message | 18 | 7 | 15 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 0 | 25 | 15 | 0 |

## dash by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| drop-close | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 2/2, 100.0% (34.2–100.0) |
| drop-open | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| drop-quote | 4 | 0 | 3/4, 75.0% (30.1–95.4) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| swap-tokens | 11 | 0 | 2/11, 18.2% (5.1–47.7) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |

dash, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 10 | 10 | 0 | 0 |
| S2 error on stderr | 10 | 0 | 10 | 0 |
| S3 names the slip | 10 | 0 | 10 | 0 |
| S4 place distance | 0 | 10 | 10 | 0 |
| S5 fix round trip | 0 | 10 | 10 | 0 |
| S6 quoted input verbatim | 0 | 0 | 20 | 0 |
| S7 last line agrees | 10 | 0 | 10 | 0 |
| S8 noise before the message | 10 | 0 | 10 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 2 | 8 | 10 | 0 |

## git by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 16 | 0 | 16/16, 100.0% (80.6–100.0) | 16/16, 100.0% (80.6–100.0) | 16/16, 100.0% (80.6–100.0) | 0/16, 0.0% (0.0–19.4) | 3/16, 18.8% (6.6–43.0) |
| subcommand-typo | 9 | 0 | 9/9, 100.0% (70.1–100.0) | 9/9, 100.0% (70.1–100.0) | 9/9, 100.0% (70.1–100.0) | 9/9, 100.0% (70.1–100.0) | 9/9, 100.0% (70.1–100.0) |
| missing-operand | 3 | 0 | 2/3, 66.7% (20.8–93.9) | 2/2, 100.0% (34.2–100.0) | no data | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| swap | 6 | 0 | 3/6, 50.0% (18.8–81.2) | 3/3, 100.0% (43.9–100.0) | 1/3, 33.3% (6.1–79.2) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| drop-close | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-open | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-separator | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-quote | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| swap-tokens | 20 | 0 | 9/20, 45.0% (25.8–65.8) | 9/9, 100.0% (70.1–100.0) | 8/9, 88.9% (56.5–98.0) | 0/9, 0.0% (0.0–29.9) | 0/9, 0.0% (0.0–29.9) |

git, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 47 | 15 | 0 | 0 |
| S2 error on stderr | 47 | 0 | 15 | 0 |
| S3 names the slip | 43 | 2 | 17 | 0 |
| S4 place distance | 13 | 4 | 45 | 0 |
| S5 fix round trip | 9 | 38 | 15 | 0 |
| S6 quoted input verbatim | 0 | 0 | 62 | 0 |
| S7 last line agrees | 62 | 0 | 0 | 0 |
| S8 noise before the message | 43 | 4 | 15 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 12 | 35 | 15 | 0 |

## go by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| subcommand-typo | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| missing-operand | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| swap | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 2/3, 66.7% (20.8–93.9) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| drop-close | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 3/3, 100.0% (43.9–100.0) |
| drop-open | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 1/2, 50.0% (9.5–90.5) | 2/2, 100.0% (34.2–100.0) |
| drop-separator | 4 | 0 | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) |
| swap-tokens | 11 | 0 | 9/11, 81.8% (52.3–94.9) | 9/9, 100.0% (70.1–100.0) | 9/9, 100.0% (70.1–100.0) | 0/9, 0.0% (0.0–29.9) | 4/9, 44.4% (18.9–73.3) |

go, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 24 | 3 | 0 | 0 |
| S2 error on stderr | 24 | 0 | 3 | 0 |
| S3 names the slip | 23 | 1 | 3 | 0 |
| S4 place distance | 10 | 8 | 9 | 0 |
| S5 fix round trip | 5 | 19 | 3 | 0 |
| S6 quoted input verbatim | 0 | 0 | 27 | 0 |
| S7 last line agrees | 25 | 0 | 2 | 0 |
| S8 noise before the message | 24 | 0 | 3 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 13 | 11 | 3 | 0 |

## gofmt by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| drop-close | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 2/3, 66.7% (20.8–93.9) | 1/3, 33.3% (6.1–79.2) | 3/3, 100.0% (43.9–100.0) |
| drop-open | 4 | 0 | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 0/4, 0.0% (0.0–49.0) | 4/4, 100.0% (51.0–100.0) |
| drop-separator | 4 | 0 | 3/4, 75.0% (30.1–95.4) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 3/3, 100.0% (43.9–100.0) |
| drop-quote | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 1/1, 100.0% (20.7–100.0) |
| swap-tokens | 8 | 0 | 5/8, 62.5% (30.6–86.3) | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 0/5, 0.0% (0.0–43.4) | 5/5, 100.0% (56.6–100.0) |

gofmt, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 16 | 4 | 0 | 0 |
| S2 error on stderr | 16 | 0 | 4 | 0 |
| S3 names the slip | 16 | 0 | 4 | 0 |
| S4 place distance | 6 | 10 | 4 | 0 |
| S5 fix round trip | 1 | 15 | 4 | 0 |
| S6 quoted input verbatim | 0 | 0 | 20 | 0 |
| S7 last line agrees | 18 | 0 | 2 | 0 |
| S8 noise before the message | 16 | 0 | 4 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 16 | 0 | 4 | 0 |

## jq by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 21 | 0 | 21/21, 100.0% (84.5–100.0) | 21/21, 100.0% (84.5–100.0) | 21/21, 100.0% (84.5–100.0) | 0/21, 0.0% (0.0–15.5) | 0/21, 0.0% (0.0–15.5) |
| missing-value | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| missing-operand | 2 | 0 | 0/2, 0.0% (0.0–65.8) | no data | no data | no data | no data |
| swap | 10 | 0 | 7/10, 70.0% (39.7–89.2) | 7/7, 100.0% (64.6–100.0) | 5/7, 71.4% (35.9–91.8) | 0/7, 0.0% (0.0–35.4) | 0/7, 0.0% (0.0–35.4) |
| drop-close | 7 | 0 | 7/7, 100.0% (64.6–100.0) | 7/7, 100.0% (64.6–100.0) | 5/7, 71.4% (35.9–91.8) | 0/7, 0.0% (0.0–35.4) | 2/7, 28.6% (8.2–64.1) |
| drop-open | 9 | 0 | 9/9, 100.0% (70.1–100.0) | 9/9, 100.0% (70.1–100.0) | 6/9, 66.7% (35.4–87.9) | 0/9, 0.0% (0.0–29.9) | 1/9, 11.1% (2.0–43.5) |
| drop-separator | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 2/3, 66.7% (20.8–93.9) | 0/3, 0.0% (0.0–56.1) | 0/3, 0.0% (0.0–56.1) |
| drop-quote | 7 | 0 | 7/7, 100.0% (64.6–100.0) | 7/7, 100.0% (64.6–100.0) | 7/7, 100.0% (64.6–100.0) | 0/7, 0.0% (0.0–35.4) | 0/7, 0.0% (0.0–35.4) |
| swap-tokens | 12 | 0 | 11/12, 91.7% (64.6–98.5) | 11/11, 100.0% (74.1–100.0) | 11/11, 100.0% (74.1–100.0) | 0/11, 0.0% (0.0–25.9) | 0/11, 0.0% (0.0–25.9) |

jq, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 67 | 6 | 0 | 0 |
| S2 error on stderr | 67 | 0 | 6 | 0 |
| S3 names the slip | 27 | 40 | 6 | 0 |
| S4 place distance | 14 | 23 | 36 | 0 |
| S5 fix round trip | 0 | 67 | 6 | 0 |
| S6 quoted input verbatim | 0 | 0 | 73 | 0 |
| S7 last line agrees | 71 | 0 | 2 | 0 |
| S8 noise before the message | 67 | 0 | 6 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 3 | 64 | 6 | 0 |

## make by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| swap | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-open | 6 | 0 | 1/6, 16.7% (3.0–56.4) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| swap-tokens | 11 | 0 | 0/11, 0.0% (0.0–25.9) | no data | no data | no data | no data |

make, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 4 | 16 | 0 | 0 |
| S2 error on stderr | 4 | 0 | 16 | 0 |
| S3 names the slip | 3 | 1 | 16 | 0 |
| S4 place distance | 0 | 1 | 19 | 0 |
| S5 fix round trip | 0 | 4 | 16 | 0 |
| S6 quoted input verbatim | 0 | 0 | 20 | 0 |
| S7 last line agrees | 20 | 0 | 0 | 0 |
| S8 noise before the message | 3 | 1 | 16 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 0 | 4 | 16 | 0 |

## node by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| drop-close | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 1/2, 50.0% (9.5–90.5) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-open | 5 | 0 | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 0/5, 0.0% (0.0–43.4) | 1/5, 20.0% (3.6–62.4) |
| drop-separator | 7 | 0 | 5/7, 71.4% (35.9–91.8) | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 4/5, 80.0% (37.6–96.4) | 4/5, 80.0% (37.6–96.4) |
| drop-quote | 13 | 0 | 13/13, 100.0% (77.2–100.0) | 13/13, 100.0% (77.2–100.0) | 13/13, 100.0% (77.2–100.0) | 0/13, 0.0% (0.0–22.8) | 2/13, 15.4% (4.3–42.2) |
| swap-tokens | 13 | 0 | 10/13, 76.9% (49.7–91.8) | 10/10, 100.0% (72.2–100.0) | 10/10, 100.0% (72.2–100.0) | 0/10, 0.0% (0.0–27.8) | 1/10, 10.0% (1.8–40.4) |

node, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 35 | 5 | 0 | 0 |
| S2 error on stderr | 35 | 0 | 5 | 0 |
| S3 names the slip | 15 | 20 | 5 | 0 |
| S4 place distance | 25 | 10 | 5 | 0 |
| S5 fix round trip | 4 | 31 | 5 | 0 |
| S6 quoted input verbatim | 33 | 0 | 7 | 0 |
| S7 last line agrees | 35 | 0 | 5 | 0 |
| S8 noise before the message | 35 | 0 | 5 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 8 | 27 | 5 | 0 |

## openssl by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| subcommand-typo | 6 | 0 | 6/6, 100.0% (61.0–100.0) | 6/6, 100.0% (61.0–100.0) | 6/6, 100.0% (61.0–100.0) | 0/6, 0.0% (0.0–39.0) | 3/6, 50.0% (18.8–81.2) |
| missing-value | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| missing-operand | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| swap | 4 | 0 | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 0/4, 0.0% (0.0–49.0) | 0/4, 0.0% (0.0–49.0) |

openssl, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 11 | 1 | 0 | 0 |
| S2 error on stderr | 11 | 0 | 1 | 0 |
| S3 names the slip | 11 | 0 | 1 | 0 |
| S4 place distance | 0 | 0 | 12 | 0 |
| S5 fix round trip | 0 | 11 | 1 | 0 |
| S6 quoted input verbatim | 0 | 0 | 12 | 0 |
| S7 last line agrees | 12 | 0 | 0 | 0 |
| S8 noise before the message | 11 | 0 | 1 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 3 | 8 | 1 | 0 |

## perl by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| drop-close | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-open | 5 | 0 | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 0/5, 0.0% (0.0–43.4) | 0/5, 0.0% (0.0–43.4) |
| drop-separator | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-quote | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| swap-tokens | 12 | 0 | 10/12, 83.3% (55.2–95.3) | 10/10, 100.0% (72.2–100.0) | 10/10, 100.0% (72.2–100.0) | 0/10, 0.0% (0.0–27.8) | 1/10, 10.0% (1.8–40.4) |

perl, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 18 | 2 | 0 | 0 |
| S2 error on stderr | 18 | 0 | 2 | 0 |
| S3 names the slip | 18 | 0 | 2 | 0 |
| S4 place distance | 16 | 2 | 2 | 0 |
| S5 fix round trip | 0 | 18 | 2 | 0 |
| S6 quoted input verbatim | 0 | 0 | 20 | 0 |
| S7 last line agrees | 18 | 2 | 0 | 0 |
| S8 noise before the message | 18 | 0 | 2 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 1 | 17 | 2 | 0 |

## python3 by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| missing-value | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-close | 3 | 0 | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 0/3, 0.0% (0.0–56.1) | 2/3, 66.7% (20.8–93.9) |
| drop-open | 5 | 0 | 5/5, 100.0% (56.6–100.0) | 5/5, 100.0% (56.6–100.0) | 4/5, 80.0% (37.6–96.4) | 0/5, 0.0% (0.0–43.4) | 1/5, 20.0% (3.6–62.4) |
| drop-separator | 5 | 0 | 3/5, 60.0% (23.1–88.2) | 3/3, 100.0% (43.9–100.0) | 3/3, 100.0% (43.9–100.0) | 2/3, 66.7% (20.8–93.9) | 2/3, 66.7% (20.8–93.9) |
| drop-quote | 10 | 0 | 10/10, 100.0% (72.2–100.0) | 10/10, 100.0% (72.2–100.0) | 10/10, 100.0% (72.2–100.0) | 0/10, 0.0% (0.0–27.8) | 2/10, 20.0% (5.7–51.0) |
| swap-tokens | 15 | 0 | 15/15, 100.0% (79.6–100.0) | 15/15, 100.0% (79.6–100.0) | 15/15, 100.0% (79.6–100.0) | 0/15, 0.0% (0.0–20.4) | 3/15, 20.0% (7.0–45.2) |

python3, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 38 | 2 | 0 | 0 |
| S2 error on stderr | 38 | 0 | 2 | 0 |
| S3 names the slip | 18 | 20 | 2 | 0 |
| S4 place distance | 21 | 15 | 4 | 0 |
| S5 fix round trip | 2 | 36 | 2 | 0 |
| S6 quoted input verbatim | 10 | 8 | 22 | 0 |
| S7 last line agrees | 38 | 0 | 2 | 0 |
| S8 noise before the message | 36 | 2 | 2 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 10 | 28 | 2 | 0 |

## ruby by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-close | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) |
| drop-open | 6 | 0 | 6/6, 100.0% (61.0–100.0) | 6/6, 100.0% (61.0–100.0) | 6/6, 100.0% (61.0–100.0) | 0/6, 0.0% (0.0–39.0) | 2/6, 33.3% (9.7–70.0) |
| drop-separator | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| drop-quote | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 1/2, 50.0% (9.5–90.5) |
| swap-tokens | 9 | 0 | 7/9, 77.8% (45.3–93.7) | 7/7, 100.0% (64.6–100.0) | 7/7, 100.0% (64.6–100.0) | 0/7, 0.0% (0.0–35.4) | 2/7, 28.6% (8.2–64.1) |

ruby, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 17 | 3 | 0 | 0 |
| S2 error on stderr | 17 | 0 | 3 | 0 |
| S3 names the slip | 17 | 0 | 3 | 0 |
| S4 place distance | 15 | 1 | 4 | 0 |
| S5 fix round trip | 1 | 16 | 3 | 0 |
| S6 quoted input verbatim | 6 | 4 | 10 | 0 |
| S7 last line agrees | 17 | 3 | 0 | 0 |
| S8 noise before the message | 17 | 0 | 3 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 6 | 11 | 3 | 0 |

## sqlite3 by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| swap | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 1/2, 50.0% (9.5–90.5) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-close | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| drop-open | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| drop-separator | 2 | 0 | 2/2, 100.0% (34.2–100.0) | 2/2, 100.0% (34.2–100.0) | 1/2, 50.0% (9.5–90.5) | 0/2, 0.0% (0.0–65.8) | 0/2, 0.0% (0.0–65.8) |
| swap-tokens | 13 | 0 | 13/13, 100.0% (77.2–100.0) | 13/13, 100.0% (77.2–100.0) | 7/13, 53.8% (29.1–76.8) | 0/13, 0.0% (0.0–22.8) | 1/13, 7.7% (1.4–33.3) |

sqlite3, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 20 | 0 | 0 | 0 |
| S2 error on stderr | 20 | 0 | 0 | 0 |
| S3 names the slip | 19 | 1 | 0 | 0 |
| S4 place distance | 6 | 12 | 2 | 0 |
| S5 fix round trip | 0 | 20 | 0 | 0 |
| S6 quoted input verbatim | 0 | 4 | 16 | 0 |
| S7 last line agrees | 20 | 0 | 0 | 0 |
| S8 noise before the message | 19 | 1 | 0 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 1 | 19 | 0 | 0 |

## tar by slip kind

| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (rule j1 v1, any distance) |
|---|---|---|---|---|---|---|---|
| flag-typo | 15 | 0 | 15/15, 100.0% (79.6–100.0) | 15/15, 100.0% (79.6–100.0) | 15/15, 100.0% (79.6–100.0) | 0/15, 0.0% (0.0–20.4) | 0/15, 0.0% (0.0–20.4) |
| missing-value | 1 | 0 | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 1/1, 100.0% (20.7–100.0) | 0/1, 0.0% (0.0–79.3) | 0/1, 0.0% (0.0–79.3) |
| missing-operand | 1 | 0 | 0/1, 0.0% (0.0–79.3) | no data | no data | no data | no data |
| swap | 4 | 0 | 4/4, 100.0% (51.0–100.0) | 4/4, 100.0% (51.0–100.0) | 3/4, 75.0% (30.1–95.4) | 0/4, 0.0% (0.0–49.0) | 0/4, 0.0% (0.0–49.0) |

tar, every score:

| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 20 | 1 | 0 | 0 |
| S2 error on stderr | 20 | 0 | 1 | 0 |
| S3 names the slip | 19 | 1 | 1 | 0 |
| S4 place distance | 0 | 0 | 21 | 0 |
| S5 fix round trip | 0 | 20 | 1 | 0 |
| S6 quoted input verbatim | 0 | 0 | 21 | 0 |
| S7 last line agrees | 21 | 0 | 0 | 0 |
| S8 noise before the message | 19 | 1 | 1 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 0 | 20 | 1 | 0 |
