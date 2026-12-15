# Dev-loop measurements

> Earlier Tram revisions, module versions, PR numbers and CI runs refer to private development. Use the checkout to try Tram. The earlier IDs are historical only. See [current checks](REFERENCE.md#checks) to test it locally.

Run `go run ./internal/check devloop viewloop watchloop` from the repository root. The first two checks break down the cost of rebuilding and restarting the blog. The third measures actual saves through a running `tram dev`. Each uses a disposable copy and checks the changed heading over HTTP. On Linux, including WSL2, all five warm edits of each kind must take **less than 1,000 ms each**. A fast median cannot hide a slow save. See the [current Linux checks](DECISIONS.md#verify-four-linux-jobs). Earlier measurements on other platforms are historical.

For a slow live save, check the [time inside the Go command](DECISIONS.md#trace-a-running-build) on the matching `tram dev: app ready` line in the failure log. To see more detail on a separate run, use `go run ./internal/check watchtrace`. Read the trace alongside the saved HTTP timings. The four intervals divide the build. The optional install numbers split the last interval further. The trace adds file operations and keeps the same one-second limit. A failed check still reports the later saves when it can.

Append each round's results below. Compare like hosts, Go versions and edits. Keep the measurements from earlier rounds when the app grows. Round 1 is a floor for planning. It has the smallest feature set and pays no generation or watcher cost.

The current direct checks print a separate [save time](DECISIONS.md#tell-a-file-write-from-a-build). A five-number breakdown below is the source write, generation, Go build excluding the link action, link action and restart through HTTP. Earlier four-number rows group the write with the build. In either version the total is the time from the start of the save to the changed response. Durations round independently.

## History

All times are milliseconds. The middle four columns break down a median edit. Each duration is rounded independently. Build includes all time before restart outside generation and the Go link action. Restart includes the verified HTTP response.

| Round | Environment | Edit | Generate | Build | Link | Restart | Median | Worst | Result |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| 1 | [Docker Linux](DECISIONS.md#d23-controller-edit-to-http), Go 1.27.5 | Controller | 0 | 215 | 309 | 9 | 532 | 568 | Pass |
| 1 | [Windows native](DECISIONS.md#d23-controller-edit-to-http), Go 1.27.5 | Controller | 0 | 406 | 491 | 167 | 1,064 | 1,199 | Fail |
| 1 | First GitHub Linux run, Go 1.27.4 | Controller | 0 | 214 | 289 | 6 | 509 | 522 | Pass |
| 1 | GitHub Linux with declared routes, Go 1.27.4 | Controller | 0 | 197 | 251 | 5 | 453 | 509 | Pass |
| 1 | Same GitHub Linux run, Go 1.27.4 | View | 0 | 180 | 255 | 5 | 440 | 446 | Pass |
| 1 | Windows native with declared routes, Go 1.27.5 | Controller | 0 | 376 | 486 | 152 | 1,014 | 1,070 | Fail |
| 1 | Same native Windows run | View | 0 | 405 | 485 | 157 | 1,047 | 1,115 | Fail |
| 1 | PR Linux, Go 1.27.4 | Controller | 0 | 176 | 226 | 5 | 406 | 426 | Pass |
| 1 | Same PR Linux run | View | 0 | 167 | 227 | 5 | 399 | 409 | Pass |
| 1 | PR Windows, Go 1.27.4 | Controller | 0 | 355 | 357 | 130 | 842 | 976 | Pass |
| 1 | Same PR Windows run | View | 0 | 362 | 404 | 77 | 844 | 932 | Pass |
| 1 | Windows native after D28 and LF normalization, Go 1.27.5 | Controller | 0 | 391 | 538 | 170 | 1,098 | 1,146 | Fail |
| 1 | Same native Windows run | View | 0 | 410 | 480 | 153 | 1,043 | 1,096 | Fail |
| 1 | WSL2, Linux filesystem, `17d68b1`, Go 1.27.5 | Controller | 0 | 221 | 222 | 6 | 449 | 466 | Pass |
| 1 | Same WSL2 run | View | 0 | 206 | 229 | 7 | 442 | 444 | Pass |
| 2 | WSL2, Linux filesystem, Go 1.27.5 | Controller | 0 | 232 | 260 | 7 | 498 | 509 | Pass |
| 2 | Same WSL2 run | HTML view | 5 | 235 | 268 | 6 | 514 | 525 | Pass |
| 2 | WSL2 handover, `ea163c3`, Go 1.27.5 | Controller | 0 | 232 | 259 | 6 | 497 | 525 | Pass |
| 2 | Same WSL2 run | HTML view | 5 | 225 | 261 | 7 | 498 | 539 | Pass |
| 2 | GitHub Linux, `ea163c3`, Go 1.27.4 | Controller | 0 | 247 | 337 | 6 | 590 | 677 | Pass |
| 2 | Same Linux run | HTML view | 7 | 229 | 341 | 6 | 583 | 594 | Pass |
| 2 | PR Windows, `ea163c3`, Go 1.27.4 | Controller | 0 | 384 | 407 | 143 | 934 | 1,408 | Report only |
| 2 | Same PR Windows run | HTML view | 16 | 372 | 521 | 122 | 1,031 | 1,122 | Report only |
| 2 | Final PR Linux, `1830a91`, Go 1.27.5 | Controller | 0 | 164 | 249 | 4 | 417 | 429 | Pass |
| 2 | Same Linux run | HTML view | 4 | 139 | 241 | 4 | 389 | 400 | Pass |
| 2 | Final PR Windows, `1830a91`, Go 1.27.5 | Controller | 0 | 395 | 463 | 170 | 1,028 | 1,113 | Report only |
| 2 | Same Windows run | HTML view | 19 | 388 | 529 | 143 | 1,080 | 1,338 | Report only |
| 3 | WSL2, model validation and CLI, Go 1.27.5 | Controller | 0 | 224 | 257 | 7 | 487 | 547 | Pass |
| 3 | Same WSL2 run | HTML view | 5 | 228 | 246 | 6 | 485 | 493 | Pass |
| 3 | PR Linux, `21a6b0a`, Go 1.27.5 | Controller | 0 | 141 | 224 | 6 | 371 | 379 | Pass |
| 3 | Same PR Linux run | HTML view | 5 | 133 | 231 | 5 | 373 | 375 | Pass |
| 3 | PR Windows, `21a6b0a`, Go 1.27.5 | Controller | 0 | 557 | 502 | 148 | 1,208 | 1,215 | Report only |
| 3 | Same PR Windows run | HTML view | 23 | 568 | 480 | 136 | 1,208 | 1,242 | Report only |
| 4 | WSL2 with Turbo, Go 1.27.5 | Controller | 0 | 1,049 | 646 | 13 | 1,708 | 1,777 | Fail |
| 4 | Same WSL2 run | HTML view | 7 | 967 | 530 | 40 | 1,543 | 1,618 | Fail |
| 4 | WSL2, first paired comparison | Controller | 0 | 451 | 379 | 12 | 842 | 882 | Pass |
| 4 | Same WSL2 run | HTML view | 7 | 358 | 371 | 10 | 746 | 960 | Pass |
| 4 | PR Linux, `72007b8`, Go 1.27.5 | Controller | 0 | 185 | 295 | 6 | 486 | 512 | Pass |
| 4 | Same PR Linux run | HTML view | 6 | 191 | 275 | 6 | 477 | 536 | Pass |
| 4 | PR Windows, `72007b8`, Go 1.27.5 | Controller | 0 | 765 | 814 | 494 | 2,073 | 3,666 | Report only |
| 4 | Same PR Windows run | HTML view | 16 | 322 | 467 | 149 | 953 | 1,040 | Report only |
| 5 | WSL2, new app and scaffolds, Go 1.27.5 | Controller | 0 | 223 | 253 | 6 | 482 | 499 | Pass |
| 5 | Same WSL2 run | HTML view | 5 | 228 | 260 | 7 | 499 | 528 | Pass |
| 5 | PR Linux, `e4dd0eb`, Go 1.27.5 | Controller | 0 | 195 | 290 | 6 | 491 | 495 | Pass |
| 5 | Same PR Linux run | HTML view | 6 | 190 | 290 | 6 | 492 | 494 | Pass |
| 5 | PR Windows, `e4dd0eb`, Go 1.27.5 | Controller | 0 | 389 | 405 | 178 | 972 | 1,066 | Report only |
| 5 | Same PR Windows run | HTML view | 18 | 384 | 389 | 118 | 910 | 1,071 | Report only |
| 6 | WSL2, `09e12c8`, Go 1.27.5 | Controller | 0 | 219 | 250 | 7 | 476 | 481 | Pass |
| 6 | Same WSL2 run | HTML view | 5 | 214 | 249 | 7 | 475 | 488 | Pass |
| 6 | WSL2, `c2e6f5e`, Go 1.27.5 | Controller | 0 | 513 | 544 | 11 | 1,067 | 1,657 | Fail |
| 6 | Same WSL2 run | HTML view | 7 | 418 | 420 | 11 | 857 | 1,018 | Fail |
| 6 | Final PR Linux, `c2e6f5e` | Controller | 0 | 207 | 226 | 5 | 439 | 639 | Pass |
| 6 | Same PR Linux run | HTML view | 5 | 137 | 214 | 5 | 361 | 655 | Pass |
| 6 | Final PR Windows, `c2e6f5e` | Controller | 0 | 366 | 519 | 140 | 1,025 | 1,041 | Report only |
| 6 | Same PR Windows run | HTML view | 17 | 479 | 514 | 150 | 1,159 | 1,274 | Report only |

## Round 1, December 11, 2026

The paired measurements use SQLite and the same `/posts` response. The [controller edit](blog/app/controllers/posts.go) changes “Posts”. The original view edit in `blog/app/views/posts/index.go` (now [HTML](blog/app/views/posts/index.html)) changes “New post”. The check requires the unique edited text inside the expected heading. No application sources in the checkout are modified.

| Environment | Controller samples in order | View samples in order |
| --- | --- | --- |
| GitHub Linux, amd64 | 509, 481, 453, 447, 451 | 440, 440, 437, 444, 446 |
| Windows, i7-10700K, NTFS | 1014, 1048, 1070, 1013, 987 | 1047, 1101, 1032, 1115, 1036 |
| PR Linux, amd64, `8cf35e4` | 426, 400, 406, 407, 405 | 397, 409, 399, 396, 402 |
| PR Windows, amd64, `8cf35e4` | 976, 840, 842, 860, 792 | 829, 844, 844, 812, 932 |
| Windows, i7-10700K, NTFS, D28 checkout | 1056, 1124, 1146, 1089, 1098 | 1028, 1075, 1096, 1039, 1043 |
| WSL2, amd64, `17d68b1` | 443, 466, 449, 451, 440 | 442, 438, 435, 442, 444 |

[D23](DECISIONS.md#d23-controller-edit-to-http) records the original methodology. [D26](DECISIONS.md#d26-platform-scope-of-the-dev-loop) records the open question about supported platforms.


## Round 2, December 11, 2026

The same two headings and HTTP assertions now exercise a shared layout, the byline migration and the expanded router. Each [HTML edit](blog/app/views/posts/index.html) runs the prebuilt CLI as a new process after saving and before building. The timer includes reading the declarations, generating and formatting all ten outputs, comparing them and replacing the changed file. Controller edits need no generation. There is still no watcher.

| WSL2, amd64, Go 1.27.5 | Controller samples in order | View samples in order | Generation per view edit |
| --- | --- | --- | --- |
| Initial implementation with `go mod edit -json` | 488, 495, 519, 496, 495 | 590, 615, 612, 611, 563 | 72, 72, 65, 74, 64 |
| In-process module path lookup | 498, 497, 502, 509, 493 | 503, 493, 525, 514, 521 | 4, 5, 4, 5, 5 |
| Handover rerun | 497, 491, 525, 499, 492 | 494, 486, 498, 539, 517 | 5, 4, 5, 4, 5 |

The view median went from 442 ms for the original Go-string view to 514 ms for HTML including generation. The app and build graph also changed. The two round 2 rows isolate the cost of invoking the Go command more closely, though build and link times vary between runs. No native Windows timing was available locally. The [former Windows job](https://github.com/tramhq/tram/blob/c865fb0549c22c9ee9982c28b9220b355f2853c2/.github/workflows/windows.yml) reported it on CI.


## Round 4, inline comments

The first WSL2 run missed the limit on every save. The controller edit had no generation step. Both compile and link costs increased. The unchanged check was repeated once, then run on clean copies of the previous code and the candidate in both orders. Times below are median / worst in milliseconds. The comparisons show substantial variation on both versions. They do not establish the cause of the original miss.

| WSL2, Go 1.27.5 | Controller | HTML view |
| --- | ---: | ---: |
| First run with Turbo | 1,708 / 1,777 | 1,543 / 1,618 |
| Immediate repeat | 994 / 1,233 | 822 / 994 |
| Before, `21a6b0a` | 803 / 823 | 825 / 981 |
| With Turbo | 842 / 882 | 746 / 960 |
| With Turbo | 706 / 782 | 737 / 816 |
| Before, `21a6b0a` | 685 / 763 | 709 / 742 |

## Round 6, live saves

[The live check](internal/check/watchloop.go) starts the CLI once after migration. Each timer begins immediately before writing the source and ends when HTTP returns the new heading on the original address. The first save of each kind uses a rename. After four controller saves the check introduces an undefined name. It requires the diagnostic and the last good page. The fifth controller save repairs the error with a new heading. The same check runs on the freshly scaffolded blog after deployment and browser verification.

Live measurements in milliseconds include detection, generation, building, switching the app and polling HTTP. The build breakdown above is a separate run. Subtracting medians cannot isolate the watcher's overhead.

| Environment | App | Controller median / worst | HTML median / worst | Result |
| --- | --- | ---: | ---: | --- |
| WSL2, `09e12c8`, Go 1.27.5 | Reference | 504 / 535 | 504 / 510 | Pass |
| Same WSL2 run | New | 492 / 512 | 501 / 517 | Pass |
| PR Linux, `771c251` | Reference | 607 / 609 | 610 / 1,088 | Fail |
| Push Linux, same commit | Reference | 521 / 556 | 512 / 515 | Pass |
| PR Linux, same commit | New | 594 / 600 | 579 / 585 | Pass |
| PR Windows, same commit | Reference | 1,004 / 1,079 | 977 / 1,003 | Report only |
| WSL2, `771c251`, first verification | Reference | 504 / 536 | 489 / 507 | Pass |
| Same WSL2 run | New | 512 / 522 | 512 / 513 | Pass |
| WSL2, `771c251`, later comparison | Reference | 1,769 / 1,825 | 1,760 / 2,090 | Fail |
| WSL2, two matching reads, overlapping run | Reference | 1,686 / 1,823 | 1,580 / 1,923 | Fail |
| WSL2, `c2e6f5e` | Reference | 860 / 965 | 829 / 892 | Pass |
| Same WSL2 run | New | 709 / 802 | 677 / 741 | Pass |
| PR Linux, `c2e6f5e` | Reference | 427 / 446 | 431 / 441 | Pass |
| Push Linux, same commit | Reference | 682 / 717 | 658 / 719 | Pass |
| PR Linux, same commit | New | 494 / 525 | 488 / 509 | Pass |
| PR Windows, same commit | Reference | 1,308 / 3,907 | 1,099 / 1,137 | Report only |

Independent review held an upload open across two edits. On `e040b82` the saves took 512 ms and 5.47 s. The second build waited for the original request to drain. [The fix](internal/dev/dev.go) retires the previous app in the background. On `09e12c8` the same experiment took 533 ms and 644 ms. This separate probe started just after writing and polled every 20 ms. `TestSwitchDuringRequest` checks the ordering deterministically.

The first failed PR run recorded six successful rebuilds for five HTML saves. The first of those saves followed the controller repair. A watcher reading during truncation can see a partial file even when the compiler sees the final one. `TestWatchCoalescesPartialSaves` reproduces that extra attempt. The hosted log cannot establish which file triggered it. Confirm changed inputs with a second read 5 ms later. Keep the pre-build snapshot so another edit during compilation still counts.

The slower WSL2 comparison showed a different pattern. The unmodified controller check without a watcher took 1,391–1,622 ms. HTML took 1,506–1,893 ms including 8–12 ms for generation. Only the live measurements overlapped another live run. They showed one rebuild per edit. These numbers cannot isolate a change in the watcher's cost.

The separate controller and HTML build checks on `c2e6f5e` also missed the budget while both live apps passed. Temporary trials varying Go parallelism on `771c251` did not fix slow builds. The default, four, two, eight and default settings gave controller medians of 1,612, 1,602, 2,050, 1,764 and 1,629 ms. No defaults changed. A later alternating comparison of clean copies on WSL2 passed all 80 samples. Both versions sped up. Worst times in milliseconds follow in run order.

| Revision | Controller build through HTTP | HTML build through HTTP | Live controller | Live HTML |
| --- | ---: | ---: | ---: | ---: |
| `771c251` | 559 | 567 | 629 | 583 |
| `c2e6f5e` | 593 | 568 | 600 | 596 |
| `c2e6f5e` | 597 | 569 | 595 | 552 |
| `771c251` | 568 | 522 | 562 | 551 |

## View recovery and Phase 2 baseline

PR 7 extended the live check with a real view rename, deletion and recovery after the ten timed saves. The Linux benchmark reached the saved browser reply in 14.401 seconds. Each pair below gives median / worst in milliseconds. For the two build checks, parentheses split the median into generation, compilation, link and restart through HTTP.

| Environment | Controller build | HTML build | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 457 / 556 (0, 211, 241, 5) | 383 / 406 (7, 141, 230, 5) | 441 / 446 | 438 / 447 | Pass |
| Push Linux | — | — | 659 / 691 | 650 / 661 | Pass |
| New app on Linux | — | — | 560 / 570 | 550 / 553 | Pass |
| Windows | 1,069 / 1,843 (0, 426, 531, 112) | 1,093 / 1,223 (23, 445, 492, 133) | 1,226 / 1,528 | 1,077 / 1,222 | Report only |
| WSL2, reference | 1,654 / 1,978 (0, 999, 612, 43) | 1,535 / 1,677 (9, 853, 662, 11) | 1,694 / 1,848 | 1,625 / 1,791 | Fail |
| Same WSL2 run, new app | — | — | 1,752 / 2,132 | 1,803 / 1,914 | Fail |

The WSL2 run failed on build time even without a watcher. Aggregate host CPU usage reached 100% during investigation. That observation alone does not identify a cause. The same reference tree later passed all live saves in the comparisons below. The one-second limit and system configuration stayed unchanged.

## Choosing the notification queue

All live checks used Go 1.27.5 on WSL2. First, adding a minimal River v0.51.2 worker to an already slow baseline increased controller median / worst from 1,688 / 2,089 to 2,456 / 2,722 ms. HTML went from 1,521 / 1,876 to 2,228 / 2,591 ms. A separate run of the check authoring branch alongside other work reached 992 ms for controllers and 1,215 ms for HTML. These runs cannot isolate the worker's cost.

A second comparison used an early integrated River worker. An unmodified blog reached 646 / 714 ms for controllers and 691 / 1,037 ms for HTML. With River the two pairs were 891 / 1,187 and 998 / 1,059, then 904 / 946 and 940 / 960. The original blog finished at 677 / 792 and 665 / 730. Both versions missed at least once.

The final comparison held other test work and ran the same check in the order shown below. Both notification candidates used identical controllers, mail, migration wiring, dev CLI and view sources. Only the jobs package and module dependencies differed. The baseline is `24302d0`. Package counts include the standard library. Binary sizes are bytes with cgo disabled and default link flags.

| Live check | Controller median / worst | HTML median / worst | Packages | Binary bytes |
| --- | ---: | ---: | ---: | ---: |
| Baseline | 552 / 568 | 553 / 565 | 250 | 21,124,626 |
| SQL | 573 / 641 | 581 / 618 | 255 | 21,327,490 |
| River | 823 / 919 | 742 / 816 | 344 | 30,131,427 |
| River | 728 / 758 | 706 / 723 | 344 | 30,131,427 |
| SQL | 526 / 543 | 524 / 541 | 255 | 21,327,490 |
| Baseline | 524 / 531 | 530 / 537 | 250 | 21,124,626 |

All 60 saves passed in this series. [D53](DECISIONS.md#d53-commit-a-comment-and-its-notification-together) keeps SQL. Preserve the failed samples above when assessing the remaining budget.

## Queued replies

| Environment | Controller build | HTML build | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| WSL2, `95a840d` | 595 / 606 (0, 265, 321, 9) | 542 / 559 (5, 248, 281, 8) | 579 / 1,247 | 554 / 703 | Fail |
| Same run, new app | — | — | 538 / 659 | 557 / 597 | Pass |
| WSL2, `95a840d` again | — | — | 583 / 702 | 546 / 595 | Pass |
| WSL2, `24302d0` | — | — | 561 / 590 | 528 / 557 | Pass |
| WSL2, `95a840d` again | — | — | 524 / 547 | 562 / 624 | Pass |
| WSL2, preview link, `1549d3b` | 533 / 632 (0, 244, 282, 7) | 519 / 531 (6, 223, 283, 7) | 546 / 594 | 542 / 596 | Pass |
| Same run, new app | — | — | 518 / 559 | 528 / 531 | Pass |

The initial miss was the first controller rename. The log showed one rebuild per save. Another developer test ran during that suite. The three subsequent live checks ran serially with other builds paused, including the same first rename. The full suite with the preview link passed. It included both databases, deployment, browser, the empty-directory benchmark and both notification checks.

### First hosted queue checks

| Environment, `81760e2` | Controller build | HTML build | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 592 / 613 (0, 239, 345, 8) | 601 / 661 (9, 237, 348, 7) | 664 / 682 | 668 / 761 | Pass |
| Push Linux | 494 / 509 (0, 194, 294, 6) | 493 / 558 (7, 178, 302, 6) | 554 / 581 | 546 / 567 | Pass |
| New app on Linux | — | — | 389 / 395 | 375 / 390 | Pass |
| Windows | 1,229 / 1,278 (0, 454, 554, 220) | 1,674 / 3,206 (36, 547, 781, 310) | 1,289 / 1,440 | 1,349 / 1,565 | Report only |

The Linux new app saved a browser reply in 5.251 seconds. The 3,206 ms Windows sample spent 1,739 ms restarting through HTTP.

### Final queue checks with text validation

| Environment, `2205e93` | Controller build | HTML build | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| WSL2 | 513 / 522 (0, 243, 264, 7) | 522 / 589 (6, 235, 273, 8) | 558 / 615 | 540 / 719 | Pass |
| WSL2, new app | — | — | 533 / 559 | 528 / 580 | Pass |
| PR Linux | 479 / 493 (0, 191, 283, 6) | 456 / 468 (7, 173, 271, 6) | 507 / 533 | 500 / 523 | Pass |
| Push Linux | 481 / 509 (0, 188, 286, 6) | 493 / 615 (7, 179, 301, 6) | 552 / 569 | 522 / 537 | Pass |
| New app on Linux | — | — | 656 / 998 | 624 / 642 | Pass |
| Windows | 920 / 1,013 (0, 415, 382, 124) | 934 / 947 (21, 389, 412, 112) | 990 / 1,109 | 992 / 1,053 | Report only |

Time from empty directory to a saved reply was 3.803 seconds on WSL2 and 7.174 seconds in the Linux PR check. Its 998 ms controller sample leaves little margin. Retain the full fresh-app test for new dependencies.

## Installed CLI and separate app

The new check installs the CLI from a temporary module proxy. It runs separately from the timed fresh-app benchmark. Code identifying the framework version runs during `tram new`. The watcher, generation and app sources in the initial PR were unchanged. Numbers below use WSL2 and Go 1.27.5.

| Version and run | Live reference controller | Live reference HTML | Live new controller | Live new HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| `ae19b4f` | 552 / 583 | 532 / 538 | 683 / 835 | 635 / 2,086 | Fail |
| Same candidate, serial | — | — | 540 / 552 | 549 / 573 | Pass |
| `2205e93` | — | — | 547 / 609 | 518 / 562 | Pass |
| Same baseline | — | — | 569 / 603 | 545 / 553 | Pass |
| `ae19b4f` | — | — | 591 / 1,314 | 559 / 576 | Fail |
| `dbb55fc`, timing diagnostics | 587 / 594 | 542 / 559 | 546 / 557 | 562 / 1,079 | Fail |
| Same candidate, full rerun | 545 / 557 | 573 / 596 | 531 / 600 | 562 / 586 | Pass |

The initial slow HTML rename preceded a generation error on the next in-place save (1,227 ms). The log showed eleven successful starts for startup and ten edits. The later 1,314 ms controller save had no corresponding generation error. Neither miss can be attributed to an extra successful rebuild. The build checks without the watcher stayed under budget, with worst times of 517 and 666 ms in the first run.

Live checks now retain the durations of generation, Go build and child startup in the log printed on failure. This leaves normal CLI output, the timer and verified HTTP response unchanged. The 1,079 ms edit spent 2 ms generating, 1,042 ms building and 7 ms starting. The remaining time includes writing the file, watcher detection and HTTP. The subsequent full rerun took 5.873 seconds to save a browser reply. The separate build checks peaked at 575 ms for controllers and 535 ms for HTML.

A disposable comparison varied compiler flags only for the app's own packages. All 60 saves passed. Three earlier attempts to launch Chrome stopped before any timed saves because its temporary library directory was missing from the process environment. Rerun with that directory restored. The variants showed no repeatable advantage across both apps. Keep the existing flags and normal compiler optimizations.

| App | Additional compiler flags | Live controller | Live HTML |
| --- | --- | ---: | ---: |
| Reference | `-N -l -dwarf=false` | 510 / 519 | 510 / 518 |
| Reference | `-dwarf=false` | 596 / 666 | 579 / 599 |
| Reference | None | 589 / 610 | 586 / 609 |
| New | None | 543 / 578 | 567 / 575 |
| New | `-dwarf=false` | 566 / 574 | 551 / 568 |
| New | `-N -l -dwarf=false` | 556 / 602 | 554 / 566 |

### Installed CLI on GitHub

PR 9 used Go 1.27.5. The separate app kept its post and reply through the migration on both Linux jobs. The fresh-app browser reply took 7.537 seconds. Pairs are median / worst in milliseconds. Parentheses give generation, compile, link and restart for the median sample.

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 448 / 483 (0, 184, 259, 5) | 449 / 483 (9, 173, 261, 6) | 499 / 504 | 501 / 506 | Pass |
| Push Linux | 562 / 632 (0, 233, 322, 7) | 564 / 589 (8, 227, 321, 8) | 625 / 665 | 619 / 632 | Pass |
| New app on Linux | — | — | 583 / 763 | 583 / 637 | Pass |
| Windows | 1,195 / 1,409 (0, 502, 569, 124) | 1,191 / 1,224 (24, 491, 547, 129) | 1,255 / 1,297 | 1,294 / 1,411 | Report only |

## Scheduled work

The [editor's digest](blog/app/jobs/digest.go) runs in the same binary as HTTP and the mail worker. On WSL2 with Go 1.27.5 the combined change at `18d8a7a` took 4.339 seconds from an empty directory to a saved reply. Two recurring deliveries after restart passed with no visits on both database engines.

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| WSL2 | 570 / 572 (0, 258, 302, 9) | 513 / 535 (6, 225, 274, 8) | 551 / 600 | 572 / 585 | Pass |
| WSL2, new app | — | — | 596 / 638 | 552 / 560 | Pass |
| PR Linux | 538 / 542 (0, 238, 293, 8) | 536 / 537 (8, 227, 293, 7) | 612 / 630 | 602 / 636 | Pass |
| Push Linux | 543 / 553 (0, 218, 318, 6) | 538 / 546 (8, 207, 317, 6) | 623 / 629 | 610 / 645 | Pass |
| New app on Linux | — | — | 649 / 658 | 618 / 631 | Pass |
| Windows | 1,274 / 1,296 (0, 436, 616, 223) | 1,284 / 1,292 (28, 451, 638, 167) | 1,322 / 1,345 | 1,317 / 1,341 | Report only |

The hosted fresh app on PR 10 took 45.741 seconds to reach a saved reply. All ten live saves passed. The slowest live reference save on the two hosted Linux runs was 645 ms. Windows passed the correctness checks and exceeded one second in both kinds of edit.

## Author sessions

The reference blog now includes session lookup, login and sign-out forms, and password verification. The live edit checks read the same public page. A separate browser check signs in and publishes. At `63f8339` on WSL2 and Go 1.27.5, the empty directory benchmark took 4.713 seconds to save a reply.

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| WSL2 | 646 / 695 (0, 281, 355, 10) | 639 / 654 (9, 275, 346, 9) | 689 / 740 | 631 / 672 | Pass |
| WSL2, new app | — | — | 610 / 619 | 655 / 704 | Pass |
| PR Linux | 501 / 528 (0, 197, 298, 7) | 528 / 564 (8, 212, 302, 6) | 557 / 564 | 586 / 612 | Pass |
| Push Linux | 552 / 553 (0, 242, 303, 8) | 563 / 567 (9, 241, 306, 8) | 628 / 961 | 629 / 651 | Pass |
| New app on Linux | — | — | 601 / 606 | 579 / 586 | Pass |
| Windows | 928 / 976 (0, 387, 419, 121) | 975 / 1,025 (20, 401, 404, 149) | 1,002 / 1,109 | 1,004 / 1,028 | Report only |

The PR 11 fresh app took 18.356 seconds to save a reply. Native Windows passed correctness. On the preceding scheduled-work merge, Chrome failed to start before its 25-second deadline. It had reached the standalone binary build but no saves. The same commit on rerun reached the browser reply in 26.348 seconds and every live save passed in at most 396 ms.

## Password recovery

WSL2 with Go 1.27.5. The result column covers the edit timings. The first app at `212a56c` missed the HTML budget on one rebuild. Of the 1,050 ms, 7 went to generation, 735 to work outside the link action during the build, 299 to linking and 9 to restart and HTTP. The build figure includes Go package loading and cache checks. The empty app took 6.534 seconds to save its reply.

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| First recovery | 679 / 869 (0, 279, 391, 9) | 581 / 1,050 (7, 269, 295, 10) | 633 / 880 | 661 / 770 | Fail |
| First recovery, new app | — | — | 629 / 684 | 625 / 645 | Pass |
| Form renewal | 677 / 753 (0, 297, 371, 9) | 629 / 796 (9, 280, 329, 12) | 663 / 671 | 622 / 674 | Pass |
| Form renewal, new app | — | — | 582 / 591 | 590 / 665 | Pass |
| Full rerun | 676 / 881 (0, 263, 401, 12) | 615 / 987 (9, 304, 294, 8) | 615 / 656 | 693 / 940 | Pass |
| Full rerun, new app | — | — | 658 / 710 | 724 / 807 | Pass |
| PR Linux | 587 / 654 (0, 248, 332, 7) | 589 / 625 (10, 248, 323, 8) | 681 / 693 | 657 / 672 | Pass |
| Push Linux | 407 / 429 (0, 162, 238, 6) | 427 / 432 (7, 162, 252, 6) | 473 / 513 | 478 / 495 | Pass |
| New app on Linux | — | — | 508 / 567 | 502 / 650 | Pass |
| Windows | 1,307 / 1,421 (0, 600, 562, 146) | 1,302 / 1,314 (31, 591, 540, 140) | 1,421 / 1,501 | 1,347 / 1,390 | Report only |

Two additional runs with sign-in alone bracketed two runs with recovery. All 80 samples passed with worst edits of 912, 720, 569 and 612 ms in that order. Eight action graphs showed two compiler invocations per edit. Work before the first compiler took 179–221 ms. In a disposable six-build comparison, median warm HTML build time with both drivers was 538 ms, with SQLite alone 527 ms and with PostgreSQL alone 426 ms. Those build times exclude generation, restart and HTTP. Retain both drivers and the full gate.

After form renewal, the empty app saved a reply in 4.364 seconds. In the same run one SQLite scheduled-mail check received one reply and only one spaced digest within 15 seconds. We could not reproduce this in six more runs per engine. The full rerun on the same source passed including both recurring deliveries. The empty app reached a saved reply in 6.124 seconds. Keep both the timeout and the timing miss visible.

In PR 12 the fresh app saved a reply in 9.11 seconds. Windows passed correctness. The slowest live Linux edit on the PR was a 693 ms controller save.

## Reversible Rails read and generated account access

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 382 / 520 (0, 158, 219, 5) | 386 / 400 (7, 152, 222, 5) | 426 / 429 | 409 / 433 | Pass |
| Push Linux | 607 / 660 (0, 256, 341, 10) | 609 / 647 (10, 253, 338, 8) | 697 / 737 | 674 / 718 | Pass |
| New app on Linux | — | — | 440 / 454 | 434 / 445 | Pass |
| Windows | 1,014 / 1,026 (0, 433, 435, 147) | 1,073 / 1,160 (27, 410, 480, 156) | 1,091 / 1,256 | 1,070 / 1,101 | Report only |
| WSL2, generated accounts | 562 / 636 (0, 253, 301, 8) | 585 / 592 (10, 253, 307, 15) | 617 / 691 | 588 / 629 | Pass |
| WSL2, new app | — | — | 562 / 678 | 596 / 782 | Pass |

PR 13 changed no default build paths. The new app saved its first reply in 19.591 seconds. Windows passed correctness. On the account generator branch, WSL2 with Go 1.27.5 reached the same point in 4.689 seconds. The optional Rails trial again matched 20 links at each checkpoint and caught the draft visibility change.

## File attachments

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 599 / 616 (0, 256, 335, 7) | 616 / 749 (12, 251, 345, 8) | 691 / 721 | 696 / 703 | Pass |
| Push Linux | 445 / 479 (0, 188, 252, 6) | 450 / 460 (7, 185, 252, 5) | 496 / 522 | 487 / 531 | Pass |
| New app on Linux | — | — | 633 / 671 | 632 / 635 | Pass |
| Windows | 1,025 / 1,051 (0, 317, 504, 204) | 1,075 / 1,249 (20, 327, 527, 200) | 1,028 / 1,065 | 1,002 / 1,030 | Report only |
| WSL2, first upload | 573 / 591 (0, 273, 292, 8) | 520 / 539 (7, 239, 266, 8) | 555 / 566 | 554 / 574 | Pass |
| WSL2, new app | — | — | 530 / 2,322 | 528 / 533 | Fail |
| WSL2, repeat | 552 / 742 (0, 244, 301, 7) | 537 / 541 (7, 236, 286, 8) | 557 / 572 | 539 / 571 | Pass |
| WSL2, new app | — | — | 548 / 619 | 553 / 672 | Pass |
| WSL2, checked ownership | 523 / 548 (0, 246, 270, 8) | 543 / 595 (7, 246, 282, 8) | 585 / 1,907 | 555 / 558 | Fail |
| WSL2, new app | — | — | 551 / 619 | 540 / 570 | Pass |
| WSL2, rerun | 585 / 821 (0, 288, 289, 8) | 567 / 596 (8, 254, 297, 8) | 577 / 583 | 619 / 688 | Pass |
| WSL2, new app | — | — | 546 / 556 | 524 / 565 | Pass |

PR 14 reached a saved browser reply in 7.597 seconds. Windows passed correctness. The four WSL2 runs used Go 1.27.5. Each pair used the same application code. The fresh apps reached a saved reply in 3.620, 3.614, 4.023 and 7.191 seconds respectively. After the first run, four additional fresh apps alternated the baseline and upload revisions in the order baseline, upload, upload, baseline. All 40 edits passed with worst times of 619, 602, 554 and 530 ms.

Two timed runs failed. The third controller save in the first new app spent 2.290 of 2.322 seconds building. The third live controller save in the blog after the foreign key change spent 1.887 of 1.907 seconds building. The same changes passed on rerun. Neither miss recorded a Go action graph.

In a separate instrumented run, an HTML save took 1,112 ms. Before its first recorded action Go spent 528 ms compared with 103 and 120 ms on the neighboring edits. The two compiler commands took 39 ms each. The link action took 348 ms. Host I/O pressure during that build was under 1 ms. A temporary in-memory build directory reduced median writes from about 16 MiB to under 1 MiB without improving median latency. This evidence cannot identify the cause of the two earlier controller misses. Keep the default directory and one-second limit.

## Local files and the S3 adapter

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 507 / 515 (0, 210, 290, 7) | 525 / 526 (8, 216, 295, 6) | 610 / 625 | 578 / 629 | Pass |
| Push Linux | 580 / 589 (0, 257, 315, 8) | 587 / 593 (10, 254, 316, 7) | 653 / 676 | 679 / 827 | Pass |
| New app on Linux | — | — | 492 / 513 | 487 / 539 | Pass |
| Windows | 1,184 / 1,230 (0, 475, 560, 149) | 1,224 / 1,247 (35, 477, 571, 142) | 1,275 / 1,305 | 1,271 / 1,302 | Report only |
| WSL2 with S3 | 603 / 621 (0, 265, 329, 8) | 620 / 649 (7, 268, 337, 9) | 640 / 665 | 638 / 671 | Pass |
| WSL2, new app | — | — | 538 / 552 | 540 / 553 | Pass |

PR 15 reached a saved reply in 11.739 seconds. Windows passed correctness. The S3 candidate on WSL2 with Go 1.27.5 reached a saved reply in 3.781 seconds.

Before integration we linked four variants into the same blog. We exercised each provider with a local HTTP transport and built with cgo off. The directory version and MinIO Go with the updated compression library were 21,709,973 and 24,722,541 bytes. The AWS client with explicit credentials and the full configuration chain were 30,590,068 and 34,910,282 bytes. The command-line tool imports none of those SDKs.

Of 80 live saves in the Go 1.27.5 comparison, two directory HTML saves took 1,178 and 1,140 ms and one controller save in the AWS configuration variant took 1,016 ms. The 30 MinIO saves across Go 1.27.5 and 1.26.12 passed, including the updated compression dependency. These are short comparisons on a variable host. See [D64](DECISIONS.md#d64-change-the-object-store-at-startup) for the choice.

## The complete blog journey

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 597 / 622 (0, 239, 350, 8) | 598 / 630 (9, 230, 352, 7) | 652 / 720 | 661 / 716 | Pass |
| Push Linux | 620 / 661 (0, 244, 368, 7) | 623 / 651 (9, 238, 368, 8) | 698 / 726 | 697 / 721 | Pass |
| New app on Linux | — | — | 390 / 407 | 393 / 403 | Pass |
| Windows | 1,211 / 1,283 (0, 415, 619, 177) | 1,184 / 1,210 (25, 391, 599, 169) | 1,254 / 1,396 | 1,174 / 1,500 | Report only |
| WSL2 first | 632 / 686 (0, 287, 335, 10) | 636 / 651 (8, 272, 348, 9) | 641 / 679 | 642 / 1,067 | Fail |
| WSL2, new app | — | — | 535 / 567 | 523 / 531 | Pass |
| WSL2 repeat | 591 / 602 (0, 257, 326, 9) | 608 / 628 (7, 265, 327, 9) | 620 / 633 | 616 / 670 | Pass |
| WSL2, new app | — | — | 530 / 544 | 560 / 1,701 | Fail |
| WSL2 third | 614 / 638 (0, 268, 337, 8) | 625 / 664 (7, 256, 352, 10) | 673 / 689 | 659 / 664 | Pass |
| WSL2, new app | — | — | 568 / 602 | 605 / 619 | Pass |

PR 16 reached a saved browser reply in 21.208 seconds. Windows passed correctness. The WSL2 runs used Go 1.27.5 and the same app code. New apps took 3.713, 3.788 and 4.270 seconds to reach a saved reply. The fifth live HTML save in the blog took 1,067 ms including 1,037 ms to build. On the repeat, the fifth live HTML save in the new app took 1,701 ms including 1,658 ms to build. All saves met the limit on the third run. The cause of the long builds is still open.

Go 1.26.12 passed the whole Phase 2 journey on both databases. Two additional SQLite test runs failed during heavy local I/O. Competing schedulers and workers hit a busy database. In the second run a worker saw a temporary mail failure and still had one message pending at the ten-second deadline. Neither timeout changed. The full tests passed on both engines with temporary files on a memory-backed filesystem and again on the original filesystem. The competing scheduler test also passed on the original filesystem in 4.727 seconds and 20 times in memory-backed files. In a separate recovery probe a writer held SQLite for 5.5 seconds. The worker reported the lock, retried and delivered once, with zero pending, in 6.345 seconds. The probe does not explain the earlier missed digest.

## WSL2 tool lookup during a save

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 571 / 684 (0, 222, 342, 7) | 563 / 594 (8, 220, 328, 7) | 641 / 658 | 635 / 638 | Pass |
| Push Linux | 554 / 589 (0, 218, 328, 7) | 560 / 573 (8, 217, 327, 8) | 620 / 648 | 618 / 683 | Pass |
| New app on Linux | — | — | 541 / 577 | 539 / 547 | Pass |
| Windows | 1,414 / 1,452 (0, 589, 683, 142) | 1,483 / 1,537 (29, 608, 709, 137) | 1,521 / 1,642 | 1,558 / 1,622 | Report only |
| WSL2, probe once | 656 / 754 (0, 270, 377, 9) | 673 / 695 (8, 263, 391, 11) | 657 / 701 | 729 / 731 | Pass |
| WSL2, omit drive paths | 633 / 648 (0, 234, 390, 9) | 621 / 639 (7, 232, 372, 9) | 755 / 770 | 737 / 800 | Pass |
| WSL2, unchanged | 960 / 1,041 (0, 459, 487, 14) | 787 / 856 (9, 323, 444, 12) | 765 / 796 | 785 / 834 | Fail |
| WSL2, probe commit | 628 / 659 (0, 220, 397, 10) | 648 / 777 (9, 249, 381, 9) | 603 / 623 | 629 / 756 | Pass |
| WSL2, integrated | 529 / 549 (0, 201, 316, 11) | 559 / 634 (7, 203, 340, 9) | 569 / 580 | 560 / 581 | Pass |
| WSL2, new app | — | — | 475 / 492 | 469 / 477 | Pass |

PR 17 reached a saved browser reply in 15.473 seconds. Windows passed correctness. For the three local comparisons we used the app at `ce16d39` with Go 1.27.5. First we queried Go for the optional compiler once and avoided repeating a missing-tool search. Then we tried removing only mounted Windows drive paths from the child build. Finally we ran unmodified Tram. All 20 measured saves in each trial variant passed. The third controller edit with the unmodified app took 1,041 ms, including 576 ms linking. These sequential runs held the app constant. They could not hold host load constant.

**Where the delays occur.** During a slower period we took 131 diagnostic samples after changing a generated view in the live discussion branch. Each change forced a fresh build. This excludes the watcher, regeneration, restart and HTTP. Every build in that period exceeded one second. We sampled waits in 91 builds. All 37 using the inherited search path waited on the WSL filesystem bridge. None of 54 controls did. In one 3,506 ms build, 1,798 ms elapsed before the first Go action. In another, with only Linux directories, 2,432 ms elapsed between the first compilation and linking. Compiler commands accounted for 285 ms, with repeated waits for local filesystem buffers.

In a separate set of 40 builds without thread sampling, excluding Windows drives lowered median time before the first action from 467 to 96 ms. Median build time went from 1,689 to 1,389 ms. Moving the temporary files and output to memory lowered it to 1,312 ms. An explicit path for the missing optional compiler gave a median 92 ms before the first action. Four-way parallelism and a smaller process limit gave little benefit in the earlier tests. This identifies one avoidable source of latency. It does not assign a cause to past misses or explain the sustained time spent linking.

The follow-up run at `5b5f320` exercised the chosen build environment. The integrated run at `f2d7427` also included the additional diagnostic output for slow builds. Both passed all blog edits. The integrated run reached a saved reply in the new app in 3.595 seconds.

## Live replies and public downloads

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 503 / 545 (0, 181, 316, 6) | 506 / 523 (6, 175, 319, 6) | 568 / 591 | 549 / 557 | Pass |
| Push Linux | 486 / 491 (0, 178, 302, 6) | 491 / 513 (6, 178, 301, 6) | 526 / 549 | 528 / 533 | Pass |
| New app on Linux | — | — | 682 / 689 | 666 / 698 | Pass |
| Windows | 1,166 / 1,214 (0, 413, 605, 147) | 1,197 / 1,271 (23, 404, 580, 191) | 1,214 / 1,251 | 1,269 / 1,319 | Report only |
| Merged Linux | 643 / 647 (0, 275, 359, 8) | 680 / 979 (16, 290, 364, 10) | 740 / 758 | 727 / 1,039 | Fail |
| Merged Linux repeat | 527 / 532 (0, 218, 302, 7) | 511 / 518 (7, 201, 296, 6) | 579 / 586 | 565 / 597 | Pass |
| WSL2 first | 625 / 998 (0, 268, 347, 10) | 625 / 3,061 (7, 264, 345, 9) | 676 / 696 | 654 / 731 | Fail |
| WSL2, new app | — | — | 555 / 651 | 556 / 619 | Pass |
| WSL2 repeat | 600 / 3,254 (0, 269, 322, 9) | 669 / 708 (9, 283, 369, 8) | 663 / 734 | 645 / 743 | Fail |
| WSL2, new app | — | — | 1,897 / 2,250 | 1,682 / 1,962 | Fail |
| WSL2, compiler probe | 1,140 / 1,261 (0, 430, 680, 30) | 1,237 / 1,346 (11, 455, 749, 23) | 1,183 / 1,520 | 1,128 / 1,167 | Fail |
| WSL2, new app | — | — | 893 / 1,025 | 746 / 848 | Fail |
| WSL2, live files | 538 / 583 (0, 194, 335, 9) | 585 / 662 (7, 194, 376, 8) | 611 / 627 | 571 / 2,064 | Fail |
| WSL2, new app | — | — | 508 / 570 | 488 / 497 | Pass |
| WSL2, same live files | 532 / 541 (0, 201, 322, 9) | 525 / 600 (7, 192, 317, 8) | 537 / 544 | 527 / 544 | Pass |
| WSL2, new app | — | — | 454 / 482 | 461 / 477 | Pass |

PR 18 reached a saved reply in 5.811 seconds. Windows passed correctness. On merged main (`692f08f`) the fourth live HTML edit took 1,039 ms, including a 997 ms build. This stopped the job before its browser checks. On the same commit, the repeated job completed all checks with a worst edit of 597 ms. The separate empty-app run on main took 6.907 seconds to a saved reply and met both edit limits.

**Live discussion on WSL2.** The successive new apps reached a saved reply in 3.717, 11.670, 6.449, 5.661 and 3.521 seconds. The first two runs preceded the compiler lookup change. A 3,061 ms HTML edit and a 3,254 ms controller edit spent 2,688 and 2,896 ms of the build outside the link step. [D66](DECISIONS.md#d66-keep-an-open-discussion-current) records two browser failures in these runs. After the lookup change all 20 measured blog edits in one run still exceeded a second. The ten direct builds spent 73–116 ms before the first action and 668–802 ms linking. After adding live downloads the first live HTML save took 2,064 ms with just 524 ms accounted for by generation, build and startup. Another run of the timing checks on that same tree passed. The misses remain unexplained.

**What we tried.** On the blog with the new cache and container work, 76 warm diagnostic builds all completed under a second on this host. This excludes generation, the watcher, startup and HTTP. An experiment limiting compiler optimizations in app code and raising the child process garbage collection target saved 4.2% on paired controller edits and 7.4% on views. Peak memory rose by roughly 25 MiB. With both storage and database adapters the median of four controller builds was 534 ms. With just local storage it was 466 ms, without SQLite 429 ms and dropping both 360 ms. We kept the adapters and existing build flags. These experiments do not reproduce sustained slow linking.

## Public reply cache and ordered updates

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR before cancellation fix | 789 / 811 (0, 295, 486, 8) | 788 / 940 (10, 279, 491, 8) | 874 / 912 | 857 / 901 | Pass |
| Push before fix | 498 / 547 (0, 186, 305, 7) | 507 / 561 (8, 195, 297, 7) | 528 / 531 | 530 / 551 | Pass |
| New app before fix | — | — | 610 / 626 | 605 / 606 | Pass |
| Windows before fix | 1,249 / 1,302 (0, 473, 628, 148) | 1,271 / 1,395 (28, 459, 619, 164) | 1,310 / 1,340 | 1,324 / 1,357 | Report only |
| PR Linux | 449 / 466 (0, 175, 268, 6) | 453 / 643 (7, 170, 270, 6) | 497 / 516 | 499 / 532 | Pass |
| Push Linux | 597 / 669 (0, 228, 362, 8) | 615 / 638 (9, 232, 366, 9) | 672 / 703 | 681 / 705 | Pass |
| New app on Linux | — | — | 476 / 520 | 465 / 475 | Pass |
| Windows | 2,694 / 3,787 (0, 1,149, 1,101, 444) | 4,151 / 12,007 (46, 1,782, 1,714, 609) | 5,575 / 6,219 | 2,012 / 2,980 | Report only |
| WSL2 live fix | 529 / 534 (0, 195, 326, 9) | 521 / 551 (7, 196, 310, 8) | 796 / 866 | 555 / 574 | Pass |
| WSL2, new app | — | — | 472 / 475 | 474 / 479 | Pass |
| WSL2 first cache | 546 / 3,235 (0, 203, 334, 9) | 524 / 540 (7, 193, 315, 9) | 548 / 591 | 560 / 564 | Fail |
| WSL2, new app | — | — | 499 / 558 | 470 / 474 | Pass |
| WSL2 cache with fix | 524 / 543 (0, 204, 311, 9) | 519 / 549 (7, 192, 312, 8) | 548 / 556 | 606 / 630 | Pass |
| WSL2, new app | — | — | 457 / 474 | 461 / 518 | Pass |

PR 19 reached a saved reply in 19.227 seconds before the cancellation fix and 14.507 seconds after it. Windows passed correctness both times. The second Windows runner reported a 12,007 ms HTML save, with 7,728 ms for restart and HTTP and 3,060 ms in the link action. The revised live branch on WSL2 reached a saved reply in 4.800 seconds.

**Caching.** New apps reached a saved reply in 3.665 and 7.156 seconds on WSL2. The first run’s slow controller edit on the blog took 3,235 ms. Go spent 49 ms before its first action, 952 ms between the first action and linking, 317 ms in the link action and 1,905 ms after it. The second run used the revised cancellation path and passed. These samples do not establish a connection between cancellation and build speed.

## Package a single executable

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 687 / 742 (0, 286, 392, 9) | 705 / 735 (11, 290, 395, 9) | 786 / 793 | 783 / 795 | Pass |
| Push Linux | 608 / 736 (0, 250, 351, 8) | 599 / 634 (9, 245, 339, 7) | 681 / 705 | 666 / 693 | Pass |
| New app on Linux | — | — | 552 / 557 | 569 / 680 | Pass |
| Windows | 1,548 / 1,561 (0, 537, 793, 219) | 1,580 / 1,603 (33, 532, 800, 215) | 1,639 / 1,741 | 3,226 / 4,466 | Report only |
| WSL2 packaging | 537 / 579 (0, 197, 331, 9) | 567 / 584 (7, 211, 341, 9) | 574 / 598 | 574 / 636 | Pass |
| WSL2, new app | — | — | 466 / 483 | 492 / 579 | Pass |

PR 20 reached a saved reply in 16.169 seconds. Windows passed correctness. The slowest live HTML edit took 4,466 ms there. On WSL2 the packaging branch used Go 1.27.5 and reached a saved reply in 4.062 seconds. Its slowest reference edit took 636 ms.

## Upgrade an installed app

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 437 / 444 (0, 171, 259, 8) | 436 / 444 (7, 164, 259, 6) | 484 / 500 | 479 / 507 | Pass |
| Push Linux | 552 / 584 (0, 219, 326, 7) | 554 / 584 (9, 217, 320, 7) | 625 / 663 | 620 / 623 | Pass |
| New app on Linux | — | — | 583 / 653 | 569 / 601 | Pass |
| Windows | 1,460 / 1,812 (0, 667, 652, 140) | 1,527 / 1,561 (34, 703, 648, 142) | 1,617 / 1,697 | 1,609 / 1,637 | Report only |
| WSL2 upgrading | 541 / 610 (0, 215, 318, 8) | 520 / 528 (7, 194, 310, 9) | 549 / 1,721 | 558 / 575 | Fail |
| WSL2, new app | — | — | 465 / 493 | 566 / 658 | Pass |
| WSL2 repeat | 521 / 527 (0, 195, 318, 8) | 549 / 591 (7, 206, 327, 9) | 554 / 555 | 551 / 572 | Pass |

PR 21 reached a saved reply in 5.636 seconds. The Phase 3 job passed on both databases. Windows passed correctness. Its slowest edit took 1,812 ms.

The journal upgrade check on WSL2 reached a saved reply in 3.603 seconds. Repairing a broken controller on the blog took 1,721 ms, with 4 ms generating, 1,689 ms building and 7 ms starting. The ten other live saves in the fresh app all passed. A repeat of `devloop viewloop watchloop` on the identical source passed with a worst time of 591 ms. The extra test dependency lives only in a disposable module built later during the consumer check. We have no evidence that it affected the missed edit.

## Locate delays in a live edit

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 502 / 525 (0, 182, 313, 7) | 490 / 497 (7, 177, 299, 6) | 533 / 547 | 544 / 575 | Pass |
| Push Linux | 434 / 436 (0, 169, 260, 6) | 441 / 456 (7, 170, 259, 6) | 477 / 499 | 488 / 516 | Pass |
| New app on Linux | — | — | 513 / 519 | 502 / 512 | Pass |
| Windows | 1,545 / 1,576 (0, 638, 695, 212) | 1,540 / 1,564 (36, 676, 682, 146) | 1,590 / 1,699 | 1,648 / 1,694 | Report only |
| WSL2 diagnostics | 526 / 554 (0, 195, 322, 9) | 551 / 622 (7, 202, 333, 8) | 588 / 685 | 597 / 636 | Pass |
| WSL2, new app | — | — | 490 / 506 | 469 / 498 | Pass |
| WSL2 after upgrade | 538 / 2,197 (0, 214, 316, 8) | 540 / 616 (7, 206, 318, 9) | 570 / 579 | 604 / 1,102 | Fail |
| WSL2, new app | — | — | 474 / 516 | 484 / 513 | Pass |
| WSL2 repeat | 530 / 553 (0, 198, 322, 9) | 599 / 853 (7, 205, 375, 12) | 594 / 723 | 558 / 706 | Pass |

PR 22 reached a saved reply in 7.321 seconds. The worst Linux edit across both reference jobs took 575 ms. Windows passed correctness and reported a slowest edit of 1,699 ms.

**WSL2, Go 1.27.5.** For the two local runs the new app reached a saved reply in 8.852 and 3.949 seconds. On the second run the direct controller edit took 2,197 ms including 1,726 ms before Go’s first action. The second live HTML save took 1,102 ms. Of the 498 ms before the successful generation, 474 ms elapsed during the write itself. The watcher initially saw an incomplete file. Generation then took 4 ms, the build 589 ms, startup 7 ms and the wait for the new HTTP response 4 ms. Repeating the 20 blog edits on the same source took at most 853 ms.

**Check the accounting.** In a disposable copy, adding a 1,500 ms pause before generation failed the HTML edit at 2,067 ms. The log attributed 1,528 ms to waiting for generation, 4 to generating, 522 to building, 7 to startup and 6 to the final HTTP wait. The process swap took less than half a millisecond.

Alternate the old command (`173ecc3`) and instrumented one (`1f524b0`) in the order below. The third controller save on the second instrumented run took 2,184 ms. It spent 18 ms before generation, under half a millisecond of it writing, then 4 ms generating, 2,150 ms building, 8 ms starting and 3 ms waiting for HTTP. All 39 other saves passed. One missed build cannot establish the effect of the diagnostics.

| Live run | Controller median / worst | HTML median / worst |
| --- | ---: | ---: |
| Original | 595 / 679 | 577 / 621 |
| Instrumented | 599 / 684 | 570 / 576 |
| Instrumented | 556 / 2,184 | 552 / 576 |
| Original | 565 / 590 | 582 / 766 |

**What costs time before restart.** In a separate build-only experiment at `98d65cc`, alternate the normal output and temporary files with those on a memory-backed filesystem. Keep the Go cache on disk. For 20 warm builds each, medians and worst times were 516 / 567 ms and 520 / 641 ms. Median block output fell from about 20 MiB to 0.89 MiB. A concurrent sampler used about 13 ms per run.

With other tests running, 5 of 50 disk builds and 6 of 50 memory-backed builds missed a second. Median and worst times were 600 / 3,190 and 626 / 2,091 ms. The slowest disk build spent 2,691 ms before its first action. The Go process was sampled 101 times waiting on a metadata lookup and system-wide full I/O stall time rose by 2,285 ms. The 2,091 ms build spent 1,784 ms in the link action. In 52 consecutive samples the Go process was blocked truncating a cache file. Six of the eleven misses had no observed uninterruptible wait. These observations cannot identify a single cause.

**Does moving the cache help?** At `3f35865`, warm three caches with both database drivers. In each of 24 trials change the controller title once, build the same change with all three caches and delete each output. Repeat all six possible orders four times. Only `GOCACHE` changes. The existing shared cache took 538 / 666 ms median and worst. Fresh disk and memory-backed caches took 530 / 858 ms and 540 / 630 ms. All 72 finished in under a second. The two private caches grew to 225 and 224 MiB. Preparing them took 26 and 14 seconds respectively, once each in that order. Neither experiment includes generation, restart or HTTP. Keep the default cache and temporary directory.

## Before the first migration

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 616 / 643 (0, 230, 378, 9) | 666 / 697 (9, 243, 406, 8) | 765 / 874 | 748 / 809 | Pass |
| Push Linux | 692 / 696 (0, 290, 393, 9) | 671 / 695 (11, 282, 369, 9) | 769 / 1,025 | 752 / 758 | Fail |
| Same push, repeat | 447 / 457 (0, 173, 268, 6) | 443 / 460 (7, 166, 264, 6) | 503 / 521 | 517 / 556 | Pass |
| New app on Linux | — | — | 649 / 686 | 657 / 922 | Pass |
| Windows | 1,513 / 1,683 (0, 647, 687, 179) | 1,495 / 1,631 (31, 658, 635, 171) | 1,653 / 1,813 | 1,624 / 1,744 | Report only |
| WSL2, migration check | 531 / 563 (0, 199, 324, 9) | 530 / 578 (7, 199, 315, 8) | 583 / 602 | 532 / 548 | Pass |
| WSL2, new app | — | — | 470 / 500 | 461 / 485 | Pass |

PR 23 reached a saved browser reply in 6.246 seconds. Windows passed correctness. The first live controller edit in the push job at `7f578b8` took 1,025 ms. Waiting for generation took 13 ms including the rename, then generation took 9 ms, the Go build 991 ms and startup 7 ms. HTTP took another 5 ms. The job continued through both full journeys and the race checks. On the repeat, the same source passed with a worst edit of 556 ms.

At `2cebf93` on WSL2 with Go 1.27.5, the blog and new app both passed. The new app took 7.162 seconds to reach a saved browser reply. A separate Phase 2 trial on SQLite timed out during publishing, recovery and upload while several other checks were running. A mail queue warning preceded the timeout. The same version passed on both engines when run alone. We could not establish the cause.

## Monthly archives and existing links

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 452 / 468 (0, 171, 275, 7) | 459 / 504 (7, 167, 278, 6) | 543 / 563 | 625 / 1,039 | Fail |
| Same PR, repeat | 593 / 628 (0, 216, 367, 10) | 560 / 563 (9, 206, 337, 8) | 665 / 681 | 668 / 736 | Pass |
| Push Linux | 511 / 546 (0, 201, 303, 7) | 511 / 543 (8, 198, 298, 7) | 565 / 586 | 547 / 554 | Pass |
| New app on Linux | — | — | 696 / 946 | 512 / 572 | Pass |
| Windows | 1,483 / 1,499 (0, 662, 635, 186) | 1,514 / 1,543 (32, 660, 657, 164) | 1,650 / 1,726 | 1,629 / 1,703 | Report only |
| WSL2, archive | 657 / 740 (0, 237, 409, 10) | 752 / 809 (9, 264, 466, 13) | 694 / 885 | 820 / 824 | Pass |
| WSL2, new app | — | — | 539 / 609 | 491 / 517 | Pass |
| WSL2, upgrade | 608 / 653 (0, 243, 356, 10) | 744 / 777 (9, 261, 462, 11) | 578 / 718 | 576 / 596 | Pass |
| WSL2, new app | — | — | 493 / 1,968 | 516 / 520 | Fail |
| WSL2 new app repeat | — | — | 520 / 528 | 499 / 571 | Pass |
| WSL2, guarded archive | 537 / 577 (0, 211, 317, 10) | 529 / 555 (8, 197, 316, 9) | 598 / 601 | 595 / 624 | Pass |
| WSL2, new app | — | — | 452 / 464 | 452 / 551 | Pass |

On PR 24 the first live HTML edit took 1,039 ms. The build alone took 994 ms. The repeat used the same revision and topped out at 736 ms. On the push the slowest edit took 586 ms. The new app reached a saved reply in 13.841 s.

For the monthly archive on WSL2, the first controller save in the second new app took 1,968 ms. Writing and renaming the file took 1,486 ms. Generation started after 1,493 ms. A repeat from the same source stayed within the budget. The [migration guard](REFERENCE.md#choose-a-migration-target) and archive together passed all 30 edits. The four new apps reached a saved reply in 3.785, 3.671, 3.465 and 7.430 s respectively.

In a separate Go 1.26.12 run, a live SQLite reply timed out after 5.014 s. The server answered an asset request but did not answer the posts index in time. Two repeats on the same source passed on both databases. The cause remains open.

## A guide in each installed app

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 719 / 1,067 (0, 295, 414, 9) | 691 / 703 (11, 289, 382, 9) | 771 / 780 | 766 / 812 | Fail |
| Same PR, repeat | 575 / 612 (0, 200, 367, 8) | 542 / 599 (8, 192, 334, 7) | 642 / 646 | 583 / 623 | Pass |
| Push Linux | 682 / 710 (0, 274, 401, 7) | 701 / 719 (9, 273, 411, 8) | 741 / 752 | 767 / 778 | Pass |
| New app on Linux | — | — | 551 / 556 | 523 / 541 | Pass |
| Windows | 1,108 / 1,135 (0, 377, 544, 187) | 1,282 / 1,334 (20, 374, 639, 248) | 1,152 / 1,229 | 1,174 / 1,203 | Report only |
| WSL2, first guide | 572 / 925 (0, 219, 344, 9) | 569 / 611 (8, 204, 349, 8) | 590 / 625 | 616 / 717 | Pass |
| WSL2, new app | — | — | 483 / 499 | 644 / 1,442 | Fail |
| WSL2 new app repeat | — | — | 487 / 496 | 545 / 639 | Pass |
| WSL2 with guard | 560 / 2,425 (0, 217, 334, 9) | 544 / 651 (7, 203, 325, 9) | 694 / 764 | 590 / 612 | Fail |
| WSL2, new app | — | — | 492 / 511 | 481 / 537 | Pass |
| WSL2 blog repeat | 542 / 580 (0, 200, 333, 9) | 554 / 562 (7, 203, 334, 9) | 576 / 603 | 559 / 609 | Pass |

PR 25 took 11.16 s to a saved reply in a new app. The controller missed on a direct build at 1,067 ms. Go spent 127 ms before the first action, 358 ms from there to linking, 562 ms linking and 7 ms after that. The slowest live edit took 812 ms. A repeat of all four checks on the same PR stayed at or below 646 ms.

On WSL2 the new app reached a saved reply in 3.886 s. The first two HTML saves took 1,347 and 1,442 ms, including 840 and 867 ms writing the file. The same source reached a reply in 4.692 s on repeat and passed all edits. With the guard the new app reached a reply in 3.673 s. The blog then missed on two direct controller builds. On the 2,425 ms save, Go spent 2,037 ms between its first action and linking. On the 1,215 ms save, 732 ms passed before the first action. All 20 blog edits passed on repeat.

## Concurrent reads of one discussion

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 684 / 705 (0, 292, 383, 9) | 689 / 730 (12, 287, 382, 9) | 769 / 814 | 771 / 821 | Pass |
| Push Linux | 669 / 678 (0, 252, 410, 8) | 670 / 691 (9, 254, 399, 8) | 733 / 773 | 737 / 764 | Pass |
| New app on Linux | — | — | 451 / 458 | 441 / 450 | Pass |
| Windows | 1,598 / 1,606 (0, 710, 743, 144) | 1,624 / 1,655 (40, 713, 733, 138) | 1,789 / 1,847 | 1,724 / 1,797 | Report only |
| WSL2, reference | 553 / 965 (0, 212, 332, 9) | 573 / 680 (7, 222, 334, 9) | 569 / 574 | 580 / 610 | Pass |
| WSL2, new app | — | — | 484 / 495 | 536 / 655 | Pass |

PR 26 reached a saved reply from an empty directory in 7.052 seconds on GitHub. With [duplicate database cache writes suppressed](DECISIONS.md#avoid-rewriting-a-live-cache-entry) on WSL2, the new app took 14.332 seconds and the reference app's slowest edit took 965 ms. These are save-to-page measurements. The separate cache experiment counted committed writes and cannot predict edit latency.

## Following old chapter links through a switch back

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 558 / 568 (0, 211, 340, 7) | 554 / 864 (8, 189, 350, 7) | 644 / 663 | 628 / 937 | Pass |
| Push Linux | 584 / 593 (0, 243, 334, 7) | 597 / 633 (9, 230, 350, 8) | 645 / 677 | 655 / 683 | Pass |
| New app on Linux | — | — | 477 / 497 | 557 / 584 | Pass |
| Windows | 1,510 / 5,187 (0, 487, 686, 337) | 1,368 / 1,448 (29, 491, 642, 205) | 1,406 / 1,708 | 1,548 / 1,795 | Report only |
| WSL2, chapter trial | 543 / 787 (0, 217, 318, 8) | 539 / 660 (7, 212, 312, 8) | 548 / 1,666 | 549 / 590 | Fail |
| WSL2, new app | — | — | 498 / 606 | 450 / 567 | Pass |
| WSL2, repeat | 639 / 908 (0, 231, 398, 9) | 532 / 708 (8, 202, 315, 9) | 571 / 603 | 633 / 660 | Pass |

PR 27 reached a saved reply on GitHub in 5.089 seconds. One Windows controller build took 3,412 ms between its first action and linking, with another 790 ms in the linker. Windows timings are informational.

On WSL2 the [chapter replay](internal/check/testdata/rails/) candidate reached a saved reply from an empty directory in 8.269 seconds. The fifth live controller edit repaired an intentionally broken build in 1,666 ms. Of that, 1,116 ms went to the direct file write, 25 ms to waiting for generation, 4 ms to generating, 513 ms to building, 7 ms to startup and 1 ms to seeing the page. A build during the save reported an empty file. The previous good app kept running. The complete 20-edit repeat passed on the same revision.

**How the file was saved.** In a separate diagnostic copy, alternate direct writes and writing a temporary file then renaming it over the original. Keep the same running server and change the heading on every save. Check the old page during eight deliberate errors and repair four using each method. Time open, write, close and rename separately.

| Save method | Saves | File median / worst (ms) | Save to page median / worst (ms) |
| --- | ---: | ---: | ---: |
| Open and truncate | 20 | 0.072 / 37.925 | 617 / 734 |
| Temporary file and rename | 20 | 0.104 / 0.458 | 615 / 831 |

All 40 arrived in under a second. Three direct saves took more than a millisecond. For the slowest, opening and truncating the file took 37.848 ms. Host and guest counters sampled the underlying hard drive and Linux virtual disk during the run. The volume was busy but these samples span multiple writes and cannot attribute a single delay to a physical device. This trial did not reproduce the 1,116 ms pause. Keep both save styles in the regular check and count the whole save.

## Finding an earlier post

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| Main Linux, first | 716 / 734 (0, 296, 410, 9) | 716 / 738 (12, 292, 403, 9) | 773 / 786 | 817 / 1,033 | Fail |
| Main Linux, repeat | 591 / 602 (0, 237, 346, 8) | 614 / 632 (10, 234, 362, 8) | 710 / 715 | 661 / 732 | Pass |
| PR Linux | 536 / 557 (0, 203, 325, 7) | 547 / 551 (8, 202, 330, 7) | 601 / 635 | 579 / 607 | Pass |
| Push Linux | 542 / 564 (0, 218, 316, 7) | 553 / 578 (8, 210, 328, 7) | 608 / 672 | 605 / 622 | Pass |
| New app on Linux | — | — | 535 / 641 | 544 / 560 | Pass |
| Windows | 1,262 / 1,404 (0, 495, 612, 156) | 1,357 / 1,525 (29, 527, 616, 185) | 1,372 / 1,586 | 1,353 / 1,400 | Report only |
| WSL2, author pages | 538 / 803 (0, 205, 324, 8) | 565 / 862 (10, 218, 328, 9) | 592 / 730 | 594 / 608 | Pass |
| WSL2, new app | — | — | 496 / 739 | 472 / 540 | Pass |

On main at `412f078`, the fifth live HTML save took 1,033 ms. We measured 24 ms to generation including 1 ms writing, 7 ms generation, 988 ms build, 10 ms startup and 4 ms to the response. All other steps passed. The same commit passed on a repeat with a worst edit of 732 ms. Keep both runs. A faster disk on a developer's machine cannot address this GitHub result.

PR 28 reached a saved reply in 25.197 seconds on Linux. The author pages at `64b8b23` reached it in a new app in 7.686 seconds on WSL2 with Go 1.27.5. On both databases we also ran the blog journeys, browser history, private storage and the Go 1.26.12 app and upgrade checks.

## One condition in the posts view

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 497 / 526 (0, 192, 298, 7) | 551 / 567 (9, 195, 339, 8) | 594 / 604 | 602 / 622 | Pass |
| Push Linux | 603 / 624 (0, 241, 354, 8) | 609 / 617 (9, 250, 342, 7) | 665 / 683 | 683 / 825 | Pass |
| New app on Linux | — | — | 567 / 581 | 580 / 646 | Pass |
| Windows | 1,484 / 1,514 (0, 692, 652, 140) | 1,535 / 1,573 (34, 728, 631, 142) | 1,629 / 1,677 | 1,614 / 1,660 | Report only |
| WSL2, first view trial | 581 / 602 (0, 248, 325, 9) | 619 / 675 (8, 238, 363, 9) | 560 / 2,154 | 565 / 575 | Fail |
| WSL2, new app | — | — | 458 / 466 | 462 / 466 | Pass |
| WSL2, repeat | 554 / 587 (0, 226, 319, 9) | 589 / 607 (9, 236, 335, 9) | 597 / 622 | 599 / 735 | Pass |
| WSL2, with cache fix | 567 / 678 (0, 214, 344, 8) | 600 / 653 (9, 236, 346, 9) | 554 / 626 | 598 / 621 | Pass |
| WSL2, new app | — | — | 473 / 593 | 456 / 475 | Pass |

PR 29 reached a saved reply on Linux in 7.865 seconds. Its slowest save across the push, PR and new app was 825 ms. The preceding merge passed on the first run.

On WSL2 the first view trial at `c0445e8` took 2,154 ms for a controller repair. Of the 1,618 ms until generation, 1,596 ms went to the save itself. The repair passed on repeat. A new app reached a reply in 5.13 seconds. The later run at `3f324d9` includes the fix from PR 27. All edits passed and the new app reached a reply in 3.632 seconds. Both complete blog journeys passed on SQLite and PostgreSQL. The timing experiment cannot assign the difference to the cache change.

### What helped on WSL2

The intermittent file delays affect more than one command. On a separate run of 40 changes to the live blog, an in-place save took 0.072 ms at the median and 37.925 ms at worst. Writing a temporary file and renaming it took 0.104 and 0.458 ms. Those 20 saves per method included eight repairs after deliberate errors. The slowest responses took 734 and 831 ms respectively. We did not reproduce the multi-second write. Keep testing both methods. These samples cannot attribute an earlier problem to the host drive.

We tried two build changes with Go 1.27.5. Neither provided a reliable improvement.

* **Compiler debug information.** At `178e98d`, alternate the normal stripped build and one adding `-gcflags=all=-dwarf=false` in the order A, B, B, A. Each round covered five controller and five HTML edits in the live blog and again in a new app. The extra flag rebuilt 318 packages on first use and took 12.8 s. A normal warm-up rebuilt 29 and took 1.05 s. Blog HTML medians were 567, 516, 525 and 580 ms. New-app controller medians were 455, 453, 467 and 483 ms. One of 80 edits missed. In the last normal round a new-app controller change took 2,076 ms, including 2,039 ms in the build.
* **Compiler memory.** At `d6b2ac9`, pair the default Go build with a child process given `GOGC=400`, alternating which went first. Eight pairs per file gave 32 saves through generation, build, restart and HTTP without the watcher. All passed. With the higher setting the median paired difference was 11 ms faster on HTML and 18 ms slower on controllers. The median of the largest individual process's peak resident memory rose from about 249 to 278 MiB. No change to the environment or flags shipped.

## Opening an older archive

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 610 / 706 (0, 243, 359, 8) | 635 / 677 (10, 243, 374, 8) | 672 / 707 | 660 / 698 | Pass |
| Push Linux | 682 / 726 (0, 292, 381, 9) | 692 / 729 (12, 295, 377, 9) | 784 / 833 | 774 / 827 | Pass |
| New app on Linux | — | — | 638 / 677 | 644 / 678 | Pass |
| Windows | 1,533 / 1,575 (0, 672, 689, 172) | 1,614 / 1,670 (42, 678, 723, 171) | 1,701 / 1,707 | 1,633 / 1,788 | Report only |
| WSL2, older archive | 604 / 1,318 (0, 261, 335, 9) | 611 / 892 (7, 271, 324, 8) | 700 / 1,106 | 648 / 945 | Fail |
| WSL2, new app | — | — | 507 / 544 | 469 / 796 | Pass |
| WSL2, repeat | 676 / 773 (0, 301, 367, 9) | 601 / 683 (8, 255, 330, 8) | 685 / 748 | 618 / 1,926 | Fail |
| WSL2, reader guide | 617 / 758 (0, 268, 340, 9) | 565 / 597 (8, 216, 333, 9) | 613 / 713 | 583 / 606 | Pass |
| WSL2, new app | — | — | 531 / 574 | 500 / 565 | Pass |

PR 30 reached a saved reply on GitHub in 7.659 seconds. The slowest edit on Linux across the PR, push and new app took 833 ms.

On WSL2 with Go 1.27.5, the first archive trial at `ea10b02` took 6.145 seconds to a saved reply. During a 1,318 ms controller rebuild, 785 ms elapsed before the first build action. One watched controller edit also missed. Its wait before generation took 9 ms. The local run overlapped other test work. During a repeat, the second watched HTML edit took 1,926 ms including 1,885 ms of build time. We also observed a separate failure after a development reply. The POST redirected in 633 ms and the next GET was still waiting after 4,386 ms. The asset responded during that pause and another database-backed request timed out.

With the upgrade instructions at `b37629e`, the new app reached a reply in 12.055 seconds. The entire check passed, including the live development reply and the same timing limits. That update changes the instructions printed in a new app's README. It cannot explain faster controller builds.

## Testing an older schema

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 822 / 1,080 (0, 369, 444, 9) | 719 / 753 (12, 300, 398, 9) | 874 / 974 | 893 / 900 | Fail |
| PR Linux, repeat | 622 / 660 (0, 280, 333, 8) | 592 / 613 (10, 238, 337, 7) | 701 / 713 | 629 / 660 | Pass |
| Push Linux | 471 / 519 (0, 208, 256, 6) | 442 / 444 (7, 174, 255, 6) | 522 / 533 | 492 / 511 | Pass |
| New app on Linux | — | — | 663 / 782 | 624 / 658 | Pass |
| Windows | 1,337 / 1,457 (0, 583, 625, 129) | 1,268 / 1,342 (26, 527, 587, 128) | 1,447 / 1,553 | 1,307 / 1,343 | Report only |
| WSL2, reader tests | 588 / 944 (0, 239, 339, 9) | 652 / 680 (8, 317, 318, 9) | 684 / 852 | 601 / 666 | Pass |
| WSL2, new app | — | — | 498 / 548 | 508 / 588 | Pass |

PR 31 reached a saved reply on GitHub in 6.223 seconds. The fifth direct controller edit missed by 80 ms. Go took 128 ms before its first action, 412 ms from there to linking, 524 ms in the link action and 6 ms afterward. The remaining steps including the watcher, both integrated journeys and race checks passed. The push job on the same source passed. The unchanged PR run passed on repeat, with a slowest edit of 713 ms. This delay was on a GitHub Linux host, independently of the local filesystem.

On WSL2, Go 1.27.5 at `65599db` reached a saved reply in 8.617 seconds. The full default check passed. The separate Phase 2 journey passed. During Phase 3 a SQLite development reply took 4,632 ms to redirect and the next GET was still waiting after another 384 ms. The script asset responded, but another request for posts did not. There was no timing failure in the 30 development edits. An unchanged repeat of Phase 3 including replacement of the container passed.

During that successful repeat the host disk queue peaked at 233 requests. WSL2 reported periods of high I/O pressure. The samples covered only the repeat. They cannot identify the cause of the earlier delay.

## Reading time on an existing post

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 680 / 703 (0, 293, 380, 8) | 663 / 696 (13, 278, 364, 8) | 771 / 817 | 706 / 794 | Pass |
| Push Linux | 682 / 723 (0, 293, 381, 8) | 637 / 655 (11, 246, 374, 7) | 764 / 806 | 678 / 690 | Pass |
| New app on Linux | — | — | 577 / 689 | 712 / 827 | Pass |
| Windows | 1,094 / 1,234 (0, 411, 527, 156) | 1,060 / 1,134 (21, 369, 500, 171) | 1,200 / 1,257 | 1,051 / 1,095 | Report only |
| WSL2, reading time | 591 / 866 (0, 261, 319, 10) | 752 / 1,979 (28, 358, 356, 9) | 624 / 680 | 624 / 913 | Fail |
| WSL2, new app | — | — | 492 / 498 | 506 / 608 | Pass |
| WSL2, repeat | 634 / 711 (0, 289, 336, 9) | 599 / 655 (9, 233, 347, 10) | 626 / 628 | 640 / 749 | Pass |
| WSL2, New post | 654 / 706 (0, 272, 373, 9) | 651 / 665 (10, 257, 375, 9) | 695 / 910 | 590 / 636 | Pass |
| WSL2, new app | — | — | 481 / 493 | 518 / 530 | Pass |
| WSL2, both discussions | 603 / 649 (0, 259, 334, 9) | 563 / 617 (8, 216, 330, 9) | 622 / 731 | 586 / 611 | Pass |
| WSL2, new app | — | — | 506 / 516 | 598 / 641 | Pass |
| WSL2, validation | 670 / 713 (0, 276, 385, 9) | 647 / 750 (9, 248, 380, 11) | 785 / 867 | 774 / 799 | Pass |
| WSL2, new app | — | — | 620 / 1,019 | 601 / 658 | Fail |
| WSL2, new app repeat | — | — | 494 / 549 | 505 / 521 | Pass |

PR 32 reached a saved browser reply on GitHub in 6.204 seconds. The slowest Linux edit was 827 ms in that new app. The slowest live edit in the existing blog took 817 ms.

On WSL2 with Go 1.27.5, `f28f400` reached a reply in 9.971 seconds. Its first direct HTML edit took 1,979 ms. Go spent 102 ms before its first action, 175 ms from there to the link, 345 ms linking and 1,339 ms after the link action. Most of the delay came after linking. Repeating all 20 blog edits without a code change gave a worst time of 749 ms.

At `df9a0bd` and `ddf4294`, which changed the handling of unsent form fields in Chrome, the new apps reached a saved reply in 3.957 and 7.2 seconds. All 30 edits in each run passed. On the first run the SQLite mail worker logged a temporary database error and the scheduled delivery check passed.

At `93ebbb2` the validation retry form worked and all 20 blog edits passed. A newly generated app reached a saved reply in 7.014 seconds, then missed on the first controller edit at 1,019 ms. The write and rename together rounded to zero. Generation started after 9 ms, took 4 ms and was followed by a 993 ms build, 7 ms startup and 5 ms until the verified HTTP response. Durations are rounded independently. The same benchmark passed on repeat in a fresh app, with a reply in 7.406 seconds and a slowest edit of 549 ms. The later form changes apply only to the reference blog. They do not explain the new app's build time.

## Back on a shared browser

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 485 / 552 (0, 215, 264, 6) | 470 / 500 (8, 189, 267, 6) | 545 / 551 | 501 / 512 | Pass |
| Push Linux | 638 / 673 (0, 259, 371, 8) | 613 / 624 (13, 219, 373, 8) | 724 / 754 | 687 / 703 | Pass |
| New app on Linux | — | — | 606 / 614 | 625 / 821 | Pass |
| Windows | 1,425 / 1,683 (0, 686, 563, 175) | 1,474 / 1,741 (26, 498, 672, 278) | 1,698 / 2,163 | 1,641 / 1,728 | Report only |
| WSL2, full Chrome | 603 / 628 (0, 258, 337, 9) | 583 / 595 (8, 236, 330, 8) | 734 / 773 | 820 / 2,281 | Fail |
| WSL2, new app | — | — | 553 / 631 | 681 / 797 | Pass |
| WSL2, repeat | 595 / 645 (0, 267, 319, 9) | 565 / 594 (9, 230, 316, 9) | 637 / 1,870 | 609 / 711 | Fail |
| WSL2, live repeat | — | — | 625 / 665 | 604 / 650 | Pass |

Both initial GitHub Linux runs of PR 33 passed the timing checks. A new app reached the saved reply in 13.522 seconds. The two reference jobs then failed in Chrome. The next reader could see an unsent reply after switching accounts and going Back. [D79](DECISIONS.md#when-back-restores-the-whole-page) records why the old test timed out.

On WSL2, `3d7f421` passed the updated author check in full Chrome 158 on both databases. A new app reached the reply in 8.939 seconds. The last live HTML edit took 2,281 ms. The write rounded to zero. The development log showed a 2,234 ms build at that point, though the automatic match between the save and reload was unavailable.

At `fbec6ba`, with added checks of the browser history entries, all direct edits passed. The fourth controller save in the running app took 1,870 ms. Generation began after 31 ms including a write that rounded to zero. Generating took 5 ms, building took 1,825 ms and starting took 7 ms. The HTTP check followed the swap by 3 ms. Durations round independently. Another ten live saves at the same commit passed. The two misses remain unexplained.

## Adding an invoice to an existing app

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 679 / 700 (0, 316, 355, 7) | 636 / 671 (9, 274, 345, 7) | 742 / 783 | 698 / 730 | Pass |
| New app on Linux | — | — | 648 / 656 | 640 / 654 | Pass |
| Windows | 1,317 / 1,526 (0, 544, 595, 178) | 1,254 / 1,366 (28, 539, 535, 152) | 1,356 / 1,412 | 1,323 / 1,523 | Report only |
| Push Linux | 739 / 961 (0, 363, 367, 9) | 703 / 737 (12, 313, 369, 9) | 844 / 893 | 792 / 834 | Pass |
| WSL2, invoices | 626 / 656 (0, 256, 361, 9) | 562 / 569 (8, 232, 313, 8) | 647 / 658 | 622 / 1,637 | Fail |
| WSL2, new app | — | — | 567 / 600 | 518 / 533 | Pass |
| WSL2, repeat | 608 / 636 (0, 263, 336, 8) | 614 / 748 (8, 246, 351, 9) | 608 / 627 | 580 / 613 | Pass |
| WSL2, login guide | 628 / 643 (0, 265, 355, 9) | 632 / 1,044 (9, 241, 372, 10) | 648 / 667 | 606 / 629 | Fail |
| WSL2, new app | — | — | 489 / 511 | 503 / 521 | Pass |
| WSL2, repeat | 702 / 739 (0, 294, 398, 9) | 610 / 618 (8, 241, 352, 9) | 677 / 761 | 597 / 688 | Pass |
| WSL2, sign-in | 646 / 674 (0, 311, 327, 9) | 635 / 709 (9, 242, 374, 9) | 650 / 659 | 582 / 824 | Pass |
| WSL2, new app | — | — | 490 / 684 | 664 / 3,022 | Fail |
| WSL2, new app repeat | — | — | 496 / 579 | 491 / 774 | Pass |
| WSL2, field check | 657 / 1,157 (0, 265, 382, 11) | 619 / 1,123 (8, 226, 375, 9) | 705 / 833 | 666 / 9,324 | Fail |
| WSL2, new app | — | — | 654 / 992 | 508 / 535 | Pass |
| WSL2, repeat | 677 / 971 (0, 321, 348, 8) | 744 / 1,007 (9, 393, 333, 9) | 657 / 716 | 668 / 841 | Fail |

Both GitHub Linux jobs passed after the shared browser fix. The new app reached a saved reply in 7.286 seconds and the slowest Linux save in all three jobs took 961 ms.

At `75870c4` on WSL2 the reply took 4.662 seconds. The third live HTML save took 1,637 ms including 1,078 ms writing the file. The SQLite scheduler test stopped on a busy database after 23.27 seconds. One browser timed out with two of three replies visible. The POST had taken 1.002 seconds and its GET was still pending after another 4.012 seconds. Repeating the suites without code changes passed, with 748 ms worst for the blog. Separate trials that held a write or a commit on SQLite and then released it each delivered one message and left no pending job. They do not explain the original delays.

At `9ce9dd0` the new app reached a reply in 3.661 seconds. The direct HTML miss took 1,044 ms. Go spent 494 ms before its first action, 178 ms from there to linking, 347 ms linking and 6 ms afterward. All 20 blog edits passed on repeat with a slowest edit of 761 ms.

The installed app check at `a3bf9bc` passed on SQLite and PostgreSQL, including a change of reader in full Chrome 158. Local install checks overlapped the SQLite suite. Its queue tests took 160.235 seconds and passed. This is a reason to avoid simultaneous cold installs when testing locally. A new app reached a saved reply in 9.395 seconds. The fourth HTML save took 3,022 ms. The write accounted for 2,524 ms. An unchanged repeat reached a reply in 12.325 seconds and the slowest save took 774 ms.

At `dea955a` every new app edit passed, the slowest at 992 ms. The first reply took 13.772 seconds. In the existing blog, direct controller and HTML edits took 1,157 and 1,123 ms. Before its first action Go spent 567 and 163 ms respectively. From there to the link it took 245 and 581 ms. The slowest live HTML save took 9,324 ms. The write rounded to zero and the development log showed a 9,287 ms build at that point. Automatic correlation was unavailable. All ten live saves passed on repeat. A direct HTML edit took 1,007 ms on that repeat, 617 ms between Go's first action and the link. At 11 samples during that edit the Linux disk queue never exceeded one request. A large queue does not explain every miss. Five further HTML edits measured 624 ms at the median and 672 ms worst.

### What delayed saves on WSL2

We tried three local comparisons using disposable apps. None changes the Linux budget.

* In a Git checkout, eight pairs of warm controller builds with 98 tracked files took 700 ms at the median with Go's normal version stamp and 678 ms without it. With 4,000 more files outside the app, the medians were 718 and 710 ms. Git took 6 ms on a 1,125 ms build. Disabling the stamp loses the revision in the binary and gave little benefit here.
* In 36 live saves at `8dd0c98` with Go's action graph enabled, three missed. The slowest took 5,123 ms. The source write took less than a millisecond. The build driver spent 4,384 ms after installing the binary, including repeated waits on a memory page. The host drive's observed queue reached 255 requests and WSL recorded I/O stalls at the same time. Another build overlapped this save and the graph itself adds writes. This cannot isolate a cause.
* In a quieter trial without the graph we alternated the development binary and Go work directory between regular temporary storage and memory. The app, cache, request checks and source writes stayed on the same paths. All 32 saves passed. The controller median went from 673 to 662 ms and HTML from 617 to 600 ms. The worst saves were 830 and 707 ms on disk and in memory respectively. We could not reproduce the long stall under either condition. Keep the usual Go and temporary directory settings.

## Two views of the same title

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 772 / 812 (0, 370, 393, 9) | 758 / 794 (13, 320, 415, 9) | 963 / 975 | 844 / 868 | Pass |
| New app on Linux | — | — | 635 / 649 | 630 / 640 | Pass |
| Windows | 1,258 / 1,409 (0, 445, 583, 230) | 1,090 / 1,139 (22, 403, 522, 143) | 1,222 / 1,242 | 1,149 / 1,244 | Report only |
| Push Linux | 569 / 576 (0, 239, 323, 7) | 559 / 566 (8, 212, 332, 7) | 638 / 654 | 589 / 617 | Pass |
| WSL2, two tabs | 692 / 2,215 (0, 287, 395, 10) | 636 / 789 (9, 298, 321, 8) | 593 / 763 | 584 / 632 | Fail |
| WSL2, new app | — | — | 491 / 597 | 597 / 896 | Pass |
| WSL2, repeat | 584 / 602 (0, 265, 310, 8) | 701 / 3,260 (8, 352, 332, 9) | 640 / 668 | 566 / 830 | Fail |
| WSL2, revision limit | 634 / 891 (0, 268, 355, 10) | 754 / 1,096 (9, 406, 330, 9) | 988 / 1,154 | 798 / 1,033 | Fail |
| WSL2, new app | — | — | 506 / 1,534 | 492 / 521 | Fail |
| WSL2, repeat | 599 / 6,062 (0, 270, 319, 9) | 673 / 1,689 (9, 319, 336, 9) | 699 / 957 | 618 / 703 | Fail |
| WSL2, new app | — | — | 509 / 650 | 489 / 504 | Pass |

PR 34 reached a saved browser reply from an empty directory in 13.452 seconds on GitHub. The slowest live controller change on the PR took 975 ms. Windows passed correctness.

The title correction trial on WSL2 used `50c5130`. A new app reached a saved reply in 17.093 seconds. Across two runs all 20 live edits to the blog passed. Direct builds missed on the fourth controller edit (2,215 ms) and on a repeat with the fourth and fifth HTML edits (2,607 and 3,260 ms). Between Go’s first action and linking the builds took 1,545, 2,205 and 160 ms respectively. Before that first action the last build spent 2,762 ms. All three link steps took at most 331 ms. Five more direct HTML changes passed with median 662 ms and worst 929 ms.

At `76c7594` the new app took 9.640 seconds to a saved reply. The direct HTML miss included 684 ms between Go’s first action and linking. The second live controller edit took 1,097 ms with a 1,066 ms build. The fifth took 1,154 ms. Its build log showed 1,106 ms after a broken edit, though the automatic match was unavailable. A live HTML save took 1,033 ms, including 987 ms building. In the new app the fifth controller edit took 1,534 ms with 1,495 ms building. For these four live misses the source writes rounded to zero.

Repeating the same commands reached a saved reply in 10.070 seconds. All ten live edits in each app passed. Three direct edits missed. The first controller edit spent 5,041 ms linking and 606 ms after the link. The second took 1,828 ms, including 1,286 ms before Go's first action. An HTML save took 1,689 ms with 1,125 ms before that action. Timing misses have different causes. The next comparison varies where a temporary Go build cache lives.

**A cache comparison.** In a separate instrumented trial, 40 unique controller edits reached the expected HTTP response on WSL2. Keep the source, executable, SQLite database and diagnostic graph on ext4. Alternate a private Go cache and temporary work directory between ext4 and memory. On Go 1.27.5, with a Linux-only search path and explicit `GCCGO`, ext4 measured 631 ms median and 923 ms worst. Memory measured 699 ms median and 1,232 ms worst. The miss took 0.06 ms to write the source and 652 ms before Go's first action. The build driver was waiting on a memory page while opening a file in 15 samples.

In the second half of the comparison, all nine waits over 100 ms before the first action coincided with a file opened for writing and truncation as the Go action graph fell to zero bytes. We did not capture its path from the system call. Go 1.27.5 writes that diagnostic file twice, once before any actions and again with the timings. The live `tram dev` build does not request this file. This observation cannot explain either the 5,041 ms link or the live misses. Keep the existing defaults.

### Isolate the timing file for each build

The [direct check](internal/check/devloop.go) asks Go to record its action graph. At `76c7594`, the warm build and all five edits in each check used the same file. In the [new check](internal/check/devloop_test.go), leaving a valid warm graph and omitting the next one made the old naming rule accept timings from the previous binary.

On WSL2 we alternated the existing name and a fresh name on the same ext4 filesystem in groups of four (old, fresh, fresh, old). All 40 edits returned the expected HTTP response. Each row has ten unique edits. Times are median / worst in milliseconds.

| Direct build | Shared name | Fresh name | Misses with shared / fresh |
| --- | ---: | ---: | ---: |
| Controller | 693 / 3,884 | 571 / 627 | 2 / 0 |
| HTML | 582 / 1,168 | 569 / 593 | 2 / 0 |

Both file writes completed in every case. On two misses, the graph was open for about 632 and 450 ms before the first Go action. On a third, it was open for 578 ms after linking. All three coincided with a wait on a memory page during truncation. The fourth miss included a 3,622 ms link action. We sampled the linker child only in its first 292 ms. Later samples showed the Go driver blocked in a different file operation. That action can include work after the linker process finishes. We could not identify that file.

**Change to the check.** At `f3c1c5a`, use a graph next to each corresponding binary, including the warm build. Keep both graph writes inside the timed interval, the same edits, every HTTP assertion, the one-second maximum and all earlier measurements. A missing or malformed graph still fails. This change prevents reusing a previous build's file. It adds a few temporary files. It cannot prevent Go's second write to the same graph or remove unrelated I/O stalls. The running dev server and its checks are unchanged.

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| WSL2, separate graphs | 594 / 632 (0, 238, 347, 9) | 565 / 924 (9, 224, 324, 8) | 640 / 684 | 577 / 602 | Pass |
| WSL2, new app | — | — | 641 / 691 | 515 / 529 | Pass |

The first standard run using separate files on WSL2 at `f3c1c5a` reached a saved reply in 18.888 seconds. All 30 edits passed. It was one run. The direct check now separates its records, and the performance of the untouched live check continues to vary.

## A stable Markdown address

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 579 / 593 (0, 271, 301, 7) | 550 / 560 (9, 237, 297, 7) | 659 / 703 | 621 / 626 | Pass |
| Windows | 1,537 / 1,575 (0, 634, 732, 171) | 1,488 / 1,628 (32, 566, 731, 160) | 1,629 / 1,713 | 1,569 / 1,585 | Report only |
| New app on Linux | — | — | 666 / 670 | 649 / 657 | Pass |
| Push Linux, first | 749 / 803 (0, 370, 370, 9) | 715 / 735 (13, 320, 372, 9) | 860 / 889 | 888 / 1,188 | Fail |
| Push Linux, repeat | 607 / 625 (0, 266, 334, 8) | 577 / 595 (9, 228, 331, 8) | 680 / 741 | 642 / 707 | Pass |
| WSL2, dated download | 686 / 806 (0, 327, 350, 9) | 587 / 621 (9, 221, 348, 9) | 591 / 647 | 715 / 846 | Pass |
| WSL2, new app | — | — | 477 / 538 | 450 / 531 | Pass |

PR 35 ran the same revision on two GitHub Linux runners. The PR job peaked at 703 ms. On the first push job, live HTML save four took 1,188 ms. The time to generation was 9 ms, including a file write that rounded to zero. Generation took 11 ms, the Go build 1,149 ms, startup 9 ms and the wait from swap to the correct HTTP response 10 ms. The live server does not write an action graph, so we cannot split that build into compile and link time. Repeating the failed job on the same commit peaked at 741 ms. The new app on GitHub reached a saved reply in 7.445 seconds.

The [dated download](DECISIONS.md#d83-keep-a-public-markdown-address) at `eca4188` took 9.782 seconds from an empty directory on WSL2. The slowest of 30 edits was 846 ms. Keep the live miss above in the record. Separate timing files only address contention in the direct check.

## Return a Writebook link to Rails

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 622 / 688 (0, 288, 326, 7) | 588 / 601 (10, 247, 324, 8) | 700 / 710 | 666 / 724 | Pass |
| Windows | 1,589 / 1,614 (0, 792, 645, 152) | 1,555 / 1,594 (36, 704, 667, 147) | 1,724 / 1,752 | 1,642 / 1,696 | Report only |
| New app on Linux | — | — | 503 / 539 | 478 / 485 | Pass |
| Push Linux | 760 / 797 (0, 369, 381, 10) | 714 / 759 (13, 315, 377, 9) | 857 / 867 | 840 / 859 | Pass |
| WSL2, Writebook | 587 / 795 (0, 252, 326, 9) | 601 / 634 (9, 225, 358, 9) | 681 / 1,876 | 646 / 743 | Fail |
| WSL2, new app | — | — | 509 / 540 | 527 / 672 | Pass |
| WSL2, repeat | 637 / 919 (0, 294, 334, 9) | 675 / 822 (10, 264, 392, 9) | 655 / 864 | 634 / 925 | Pass |
| WSL2, new app | — | — | 531 / 649 | 503 / 927 | Pass |

PR 36 reached a saved reply on GitHub in 16.542 seconds. The slowest edit was 867 ms on Linux and 1,752 ms on Windows. The preceding merge on Linux peaked at 705 ms. On Windows the preceding merge took up to 9,122 ms for one live controller save. Both returned the edited page. Windows timings remain informational.

[The Writebook trial](internal/check/testdata/writebook/) added only checks and guides to the dated download. On WSL2 the first controller save by rename took 659 ms. The fourth live controller edit took 1,876 ms. The wait to generation took 13 ms, including a write that rounded to zero. Generation took 5 ms, the Go build 1,847 ms, startup 7 ms and the final HTTP wait 4 ms. The fresh apps reached a saved reply in 5.572 seconds and 18.262 seconds. The repeat passed all 30 edits at 927 ms worst. No thresholds or app code changed.

## One commit per preview

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 797 / 831 (0, 376, 412, 9) | 764 / 785 (13, 322, 420, 9) | 936 / 971 | 851 / 859 | Pass |
| Windows | 1,683 / 1,705 (0, 846, 692, 145) | 1,684 / 1,701 (39, 741, 712, 192) | 1,912 / 1,997 | 1,720 / 1,766 | Report only |
| New app on Linux | — | — | 652 / 723 | 620 / 643 | Pass |
| Push Linux | 683 / 817 (0, 320, 355, 8) | 655 / 664 (11, 276, 360, 8) | 771 / 787 | 705 / 768 | Pass |
| WSL2, preview | 612 / 643 (0, 263, 340, 9) | 1,112 / 1,603 (9, 250, 800, 54) | 606 / 623 | 578 / 636 | Fail |
| WSL2, new app | — | — | 564 / 3,757 | 582 / 602 | Fail |
| WSL2, repeat | 693 / 710 (0, 309, 374, 9) | 640 / 655 (10, 248, 373, 10) | 651 / 876 | 628 / 684 | Pass |
| WSL2, new app | — | — | 527 / 563 | 500 / 505 | Pass |

After the dated download merged, Linux peaked at 676 ms. Windows served all ten live edits, worst 3,662 ms, then missed the diagnostic for deleting a view. Of the 15 seconds shared by rename, removal and restoration, the rename used 12,770 ms, including 23 ms to generate, 5,990 ms to build and 6,757 ms to start. The unchanged rerun passed both errors, the last working page and all three file operations, worst edit 1,748 ms.

PR 37 reached a saved reply in 6.465 seconds on GitHub. On WSL2 the [mail preview change](jobs/queue.go) at `7838aaa` reached it in 10.218 seconds. The third through fifth HTML saves took 1,112, 1,603 and 1,164 ms, including 800, 813 and 588 ms in the link action. In the new app, the fourth controller save took 3,757 ms. Writing the file used 2,862 ms and the rest of the breakdown was unavailable. The fifth took 1,446 ms, including 934 ms to write. On the same code the repeat reached a saved reply in 4.738 seconds and passed all 30 edits.

Two other local checks hit their browser deadlines on SQLite, one signing in after a password reset and one uploading a file. A separate build was running and the host reported high I/O pressure. Neither trace identifies what consumed the entire deadline. Both complete journeys passed on both databases when repeated separately with Chrome 159. Keep the existing deadlines and measure delivery separately as in D85.

## Check the submitted view

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 567 / 589 (0, 244, 317, 6) | 540 / 569 (8, 209, 318, 6) | 638 / 644 | 592 / 596 | Pass |
| Windows | 1,360 / 1,744 (0, 596, 594, 169) | 1,296 / 1,396 (27, 495, 606, 168) | 1,490 / 1,495 | 1,461 / 1,669 | Report only |
| New app on Linux | — | — | 458 / 476 | 453 / 462 | Pass |
| Push Linux | 676 / 689 (0, 300, 367, 8) | 634 / 716 (11, 261, 354, 8) | 794 / 826 | 746 / 836 | Pass |
| WSL2, generation check | 569 / 574 (0, 242, 318, 9) | 575 / 638 (9, 234, 323, 9) | 602 / 618 | 560 / 589 | Pass |
| WSL2, new app | — | — | 472 / 477 | 467 / 496 | Pass |

The Writebook merge on Linux peaked at 825 ms, Windows at 2,089 ms. The new app took 7.105 seconds to a saved reply. On PR 38, setup took 16.653 seconds. The slowest edit took 836 ms on Linux and 1,744 ms on Windows.

The [generation check](REFERENCE.md#check-a-change-before-testing-it) passed before any regeneration at `7278ab1` on WSL2. This is a separate step when reviewing an app. It adds no command to an ordinary save in development. All 30 edits passed, worst 638 ms, with 4.886 seconds from an empty directory to a saved reply.

## Keep uploads out of the watcher

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 692 / 722 (0, 305, 379, 8) | 661 / 673 (11, 266, 376, 8) | 793 / 838 | 769 / 775 | Pass |
| New app on Linux | — | — | 521 / 557 | 537 / 559 | Pass |
| Windows | 1,666 / 1,777 (0, 806, 684, 175) | 1,586 / 1,659 (36, 694, 672, 184) | 1,757 / 1,857 | 1,693 / 1,799 | Report only |
| Push Linux | 820 / 918 (0, 387, 422, 10) | 789 / 817 (13, 340, 426, 10) | 967 / 988 | 908 / 925 | Pass |
| WSL2, default storage | 628 / 661 (0, 0, 284, 336, 9) | 610 / 658 (0, 9, 227, 365, 9) | 675 / 725 | 567 / 606 | Pass |
| WSL2, new app | — | — | 499 / 661 | 482 / 751 | Pass |

After the preview change merged, the slowest edit took 781 ms on Linux and 4,136 ms on Windows. The new app reached a saved reply in 14.751 seconds. PR 39 reached that point in 14.688 seconds. All 50 scored Linux edits passed. One live controller save took 988 ms.

The new five-number breakdown starts with the WSL2 run at `f8338fd`. A zero for a source write means it rounded below half a millisecond. The new app took 4.692 seconds. All 30 saves passed, worst 751 ms. These are ordinary blog and new app measurements. [The separate upload trial](DECISIONS.md#d88-let-developers-edit-the-blog-without-scanning-uploads) used 4,000 stored objects and measured CPU while waiting for edits.

## A returning reader

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 587 / 611 (0, 0, 245, 334, 7) | 596 / 640 (0, 9, 231, 346, 10) | 672 / 702 | 607 / 639 | Pass |
| New app on Linux | — | — | 475 / 479 | 451 / 467 | Pass |
| Windows | 1,680 / 1,732 (0, 0, 822, 644, 213) | 1,384 / 1,715 (0, 32, 586, 662, 105) | 1,516 / 1,583 | 1,404 / 1,434 | Report only |
| Push Linux | 650 / 736 (0, 0, 298, 344, 8) | 621 / 654 (0, 11, 258, 344, 8) | 729 / 748 | 716 / 890 | Pass |
| WSL2, returning reader | 699 / 1,025 (0, 0, 324, 365, 9) | 619 / 870 (0, 10, 240, 361, 9) | 677 / 997 | 650 / 725 | Fail |
| WSL2, new app | — | — | 521 / 534 | 540 / 787 | Pass |
| WSL2, repeat | 665 / 914 (0, 0, 267, 388, 11) | 623 / 763 (0, 9, 244, 361, 9) | 694 / 903 | 628 / 826 | Pass |
| WSL2, new app | — | — | 515 / 555 | 479 / 482 | Pass |

After PR 39 merged, Linux peaked at 753 ms and Windows at 1,251 ms. The new app reached a saved reply in 5.408 seconds. PR 40 took 14.680 seconds and its 50 Linux edits all passed, worst 890 ms.

On WSL2 at `fea9ff2`, the fifth direct controller edit took 1,025 ms. The source write rounded to zero. The build took 298 ms outside the link and 715 ms in the link action. Restart through the response took 11 ms. The slowest live edit took 997 ms. An unchanged repeat passed all 30 edits, worst 914 ms. The new app took 20.973 and 13.486 seconds. The first miss remains a failure.

A separate run of the full author journey reached Chrome’s 25-second limit while publishing on SQLite. Other local builds were running. The log reports the navigation and no HTTP status. The same source passed in isolation on both databases. The browser, recovery and upload checks and the full live discussion and container checks passed on the first run. The traces cannot identify the cause of the timeout.

## Which browser action stopped

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 743 / 780 (0, 0, 328, 406, 9) | 703 / 844 (0, 11, 285, 399, 8) | 811 / 838 | 764 / 787 | Pass |
| New app on Linux | — | — | 639 / 678 | 625 / 646 | Pass |
| Windows | 1,698 / 1,983 (1, 0, 703, 696, 298) | 1,452 / 1,578 (1, 27, 531, 758, 135) | 1,487 / 1,908 | 1,523 / 1,902 | Report only |
| Push Linux, rerun | 543 / 569 (0, 0, 234, 303, 6) | 523 / 547 (0, 8, 206, 303, 6) | 620 / 636 | 572 / 588 | Pass |
| First push Linux | 733 / 765 (0, 0, 339, 386, 7) | 716 / 749 (0, 10, 297, 400, 8) | 828 / 849 | 790 / 944 | Pass |
| WSL2, reply diagnostics | 616 / 1,151 (0, 0, 259, 348, 9) | 619 / 853 (0, 9, 244, 356, 9) | 670 / 818 | 754 / 893 | Fail |
| WSL2, new app | — | — | 527 / 1,015 | 517 / 802 | Fail |
| WSL2, unchanged | 692 / 719 (0, 0, 265, 419, 9) | 604 / 747 (0, 9, 238, 348, 9) | 623 / 716 | 569 / 630 | Pass |
| WSL2, new app | — | — | 471 / 501 | 475 / 813 | Pass |

On the first post-merge Linux run for private PR 40 all edits passed, worst 812 ms. The SQLite browser check hit its 25-second deadline and logged a Chrome document warning. The unchanged rerun passed, worst 736 ms. Windows peaked at 1,880 ms. The new app took 5.163 seconds to save a browser reply.

On private PR 41 the first branch run passed every edit, worst 944 ms. The standalone browser check timed out starting Chrome on SQLite within its 25-second allowance. The author checks passed. The same commit passed the repeated job, worst 636 ms. The PR saved its first reply from an empty directory in 8.046 seconds. Windows peaked at 1,983 ms.

On WSL2 at `5664853` the fourth direct controller edit took 1,151 ms including a link action of 898 ms. The third controller edit on a newly generated app took 1,015 ms including a 986 ms build. Both writes rounded to zero. The new app saved a reply in 11.220 seconds. An unchanged run passed all 30 saves. Its slowest edit took 813 ms and the new app took 17.105 seconds.

## Keeping a database out of the schema dump

| Host | Controller | HTML | Live controller | Live HTML | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| PR Linux | 546 / 577 (0, 0, 234, 306, 6) | 521 / 532 (0, 8, 203, 304, 6) | 597 / 613 | 568 / 580 | Pass |
| New app on Linux | — | — | 550 / 555 | 552 / 558 | Pass |
| Windows | 1,427 / 1,726 (1, 0, 598, 694, 135) | 1,389 / 1,455 (0, 33, 531, 715, 109) | 2,149 / 2,741 | 3,004 / 3,973 | Report only |
| Push Linux | 757 / 814 (0, 0, 364, 384, 9) | 745 / 755 (0, 13, 318, 405, 9) | 883 / 901 | 836 / 859 | Pass |
| WSL2, private PR 42 merge | 610 / 656 (0, 0, 269, 331, 9) | 578 / 608 (0, 9, 224, 335, 9) | 617 / 644 | 579 / 596 | Pass |
| WSL2, new app | — | — | 486 / 763 | 472 / 659 | Pass |
| Windows, local private PR 42 merge | 1,326 / 1,374 (1, 0, 664, 569, 92) | 1,256 / 1,355 (1, 46, 596, 522, 92) | 1,310 / 1,456 | 1,255 / 1,529 | Report only |
| WSL2, first guard | 593 / 668 (0, 0, 251, 333, 8) | 609 / 634 (0, 9, 253, 338, 9) | 624 / 632 | 597 / 631 | Pass |
| WSL2, new app | — | — | 463 / 489 | 501 / 5,354 | Fail |
| WSL2, unchanged | 567 / 729 (0, 0, 240, 319, 8) | 554 / 575 (0, 9, 226, 310, 9) | 630 / 641 | 623 / 678 | Pass |
| WSL2, new app | — | — | 471 / 507 | 466 / 485 | Pass |
| WSL2, companion files | 643 / 694 (0, 0, 264, 370, 10) | 596 / 644 (0, 9, 234, 344, 9) | 657 / 905 | 625 / 652 | Pass |
| WSL2, new app | — | — | 508 / 558 | 506 / 737 | Pass |
| WSL2, guide | 599 / 657 (0, 0, 278, 312, 9) | 561 / 580 (0, 9, 219, 325, 8) | 593 / 652 | 578 / 593 | Pass |
| WSL2, new app | — | — | 527 / 582 | 462 / 493 | Pass |
| Windows, local guide | 1,184 / 1,379 (1, 0, 604, 490, 89) | 1,255 / 1,417 (1, 45, 582, 535, 92) | 1,362 / 1,630 | 1,301 / 1,465 | Report only |

On the post-merge Linux run for private PR 41 the slowest edit took 775 ms. The new app saved its first reply in 16.096 seconds. Windows peaked at 1,590 ms. On private PR 42 both browser jobs passed on the first run. Linux peaked at 901 ms and the new app reached a saved reply in 15.340 seconds. Windows peaked at 3,973 ms.

The post-merge reference and acceptance jobs at `a808bdb` never started. All four jobs have zero executed steps. The merge and tested PR head `6ce4dc6` have the same Git tree. A fresh WSL2 archive of the merge passed all thirty saves, worst 763 ms, and saved a reply from an empty directory in 12.532 seconds. Hosted verification of the merge remains open.

At `dcf3b38` all reference edits on WSL2 passed. In a fresh app one live HTML edit took 5,354 ms including 4,300 ms writing the source. An unchanged run peaked at 729 ms. The new app reached a saved reply in 4.700 and 4.547 seconds. After extending the check to SQLite companion files, `09d92fb` peaked at 905 ms with the new app saving a reply in 5.378 seconds. With updated starter instructions at `3dcaef3`, all 30 edits passed. The slowest took 657 ms. A fresh app reached a saved reply in 4.369 seconds.

On SQLite, Chrome 159 reached the sign-in page after the password change but the local receiver timed out waiting ten seconds for the confirmation email. The complete Phase 2 journey passed unchanged on both databases in isolation. Phase 3 passed both engines including container replacement on the first run. No deadline changed.

Native Windows used Go 1.27.5 in a temporary directory on a local SSD. On `a808bdb` and `3dcaef3` the generated files matched first, then `test d3 cgo devloop viewloop watchloop` passed. The slowest Windows saves took 1,529 ms and 1,630 ms respectively. The operating systems, file access and workloads differ. These measurements cannot isolate disk speed.

All forty Windows saves exceeded one second. The first local Windows run omitted Git from the isolated search path. `TestStarter/AutoCRLF` passed on both revisions with Git in fresh copies. Windows could not create symbolic links with the available privileges. Nine generator cases and the new `TestSQLiteOutputLinks` therefore skipped. The two hard-link checks passed. The Linux suites cover the symbolic links and PostgreSQL.

## Checking a change once on Windows

The [workflow change](DECISIONS.md#run-windows-on-the-proposed-merge) kept every job and changed its trigger. These local tests used the same app as the preceding main, before the schema dump fix. Times are median / worst in milliseconds on Go 1.27.5. Each cell covers five saves. The new app starts in an empty directory.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| WSL2 | 1,245 / 1,468 | 1,353 / 4,984 | 776 / 843 | 731 / 2,803 |
| WSL2 new app | — | — | 672 / 10,994 | 1,329 / 4,218 |
| WSL2 unchanged | 643 / 786 | 670 / 804 | 698 / 791 | 620 / 659 |
| WSL2 new app unchanged | — | — | 502 / 530 | 526 / 640 |
| Native Windows | 1,509 / 1,789 | 1,434 / 9,799 | 1,419 / 1,554 | 1,340 / 1,459 |
| Native Windows unchanged code | 1,387 / 1,416 | 1,651 / 2,161 | 1,806 / 1,962 | 1,418 / 1,490 |

On WSL2 three controller edits took 1,328, 1,468 and 1,245 ms. Three view edits took 1,510, 1,353 and 4,984 ms. On the slowest view edit, Go took 4,267 ms before its first recorded build action. Another cold build overlapped part of this run. The fourth live view edit took 2,803 ms. The new app missed on the fifth controller edit and the first four view edits at 10,994, 4,218, 1,329, 2,600 and 1,011 ms respectively. The browser reached a saved reply in 6.425 seconds. The unchanged repeat ran separately and reached it in 4.070 seconds. Keep the one-second check.

The first Windows run failed at `TestGenerateAuthWithCustomStartup` because the local module proxy lacked test dependencies. It still ran all 20 edits. Repeating with the full dependency set passed correctness. Every edit in both runs exceeded a second. Windows reports timings under D29.

## Opening the source

[The first public commit](https://github.com/tramhq/tram/commit/bd089bed84c58f7926116f703c0e403312ff4b28) passed the [reference blog](https://github.com/tramhq/tram/actions/runs/48990395995/job/150683344952), [quality checks](https://github.com/tramhq/tram/actions/runs/48990395995/job/150683344697), [empty-directory benchmark](https://github.com/tramhq/tram/actions/runs/48990396056/job/150683344928) and [Windows](https://github.com/tramhq/tram/actions/runs/48990432334/job/150683466352). GitHub Linux reached a saved reply from an empty directory in 22.198 seconds. Each cell gives the median / worst of five edits in milliseconds.

| GitHub runner | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Linux blog | 537 / 612 | 501 / 511 | 573 / 578 | 534 / 542 |
| Linux new app | — | — | 556 / 567 | 575 / 663 |
| Windows blog | 1,393 / 1,506 | 1,386 / 1,416 | 1,534 / 1,625 | 1,435 / 1,479 |

## Editing a private draft

The [editor](DECISIONS.md#d90-resume-a-private-draft) adds a generated model, a page and a pair of routes. WSL2 with Go 1.27.5 and Chrome 159 ran the blog and the separate benchmark. Cells again give median / worst in milliseconds. Each pair of rows covers 30 edits.

| WSL2 run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 1,170 / 3,223 | 709 / 859 | 874 / 1,249 | 716 / 796 |
| New app | — | — | 572 / 749 | 566 / 760 |
| Blog unchanged | 681 / 879 | 615 / 749 | 709 / 1,138 | 653 / 831 |
| New app unchanged | — | — | 639 / 1,018 | 625 / 652 |

The first run missed the Linux budget on controller edits 1, 4 and 5 at 1,176, 3,223 and 1,170 ms and live controller edit 2 at 1,249 ms. The slowest edit spent 2,817 ms building before the link. Its source write rounded to zero. The second run missed on the first live controller edit at 1,138 ms and the new app’s second live controller edit at 1,018 ms. Their builds took 1,112 and 993 ms. The new app reached a saved browser reply in 8.202 and 5.048 seconds respectively. These are failed runs. The one-second limit still applies.

We compared the normal temporary directory, a memory-backed one twice, then the normal directory again. Only `TMPDIR` changed for those middle runs. The Go build cache stayed on disk. This covered the blog, build outputs, Go’s temporary files and the new app. The normal directory was on a WSL2 virtual disk hosted on a hard drive.

| WSL2 temporary storage | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Normal blog | 707 / 805 | 731 / 1,468 | 825 / 957 | 717 / 762 |
| Normal new app | — | — | 563 / 645 | 587 / 636 |
| Memory blog | 769 / 2,651 | 668 / 746 | 899 / 1,153 | 778 / 826 |
| Memory new app | — | — | 610 / 660 | 550 / 591 |
| Memory blog again | 655 / 743 | 648 / 699 | 748 / 3,329 | 642 / 676 |
| Memory new app again | — | — | 567 / 620 | 544 / 598 |
| Normal blog again | 649 / 689 | 617 / 690 | 672 / 717 | 627 / 655 |
| Normal new app again | — | — | 586 / 3,209 | 528 / 545 |

On the first normal run, the third view edit took 1,468 ms including 1,188 ms linking. In memory, controller edit 5 took 2,651 ms including 2,204 ms linking. Live controller edit 2 took 1,153 ms including a 1,099 ms build. On the memory repeat, live controller edit 5 took 3,329 ms including a 3,283 ms build. The last normal run passed all 20 blog edits, but the second live controller edit in the new app took 3,209 ms including a 3,189 ms build. In order, the four new apps reached a saved reply in 6.517, 3.402, 3.259 and 4.948 seconds. Temporary storage alone did not resolve the misses.

Repeating just the new-app check unchanged reached the reply in 9.164 seconds. Controller edits measured 598 / 617 ms and views 628 / 1,380 ms. View edits 4 and 5 took 1,278 and 1,380 ms, including builds of 1,250 and 1,313 ms. The benchmark failed.

## Publishing a reviewed draft

[The draft editor PR](https://github.com/tramhq/tram/pull/1) passed on the exact tree that reached [main](https://github.com/tramhq/tram/commit/b3332e9d088b723f5cd400fa26aba22714677082). All four jobs checked the same proposed merge. The [empty-directory benchmark](https://github.com/tramhq/tram/actions/runs/48994351068/job/150695921434) reached a saved reply in 16.717 seconds. Each cell gives the median / worst of five edits in milliseconds.

| Editor on GitHub | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [Linux blog](https://github.com/tramhq/tram/actions/runs/48994350897/job/150695921619) | 734 / 746 | 695 / 718 | 805 / 830 | 788 / 825 |
| Linux new app | — | — | 498 / 506 | 498 / 509 |
| [Windows blog](https://github.com/tramhq/tram/actions/runs/48994350898/job/150695921279) | 1,492 / 1,779 | 1,194 / 1,523 | 1,259 / 1,634 | 1,320 / 1,482 |

With [review and publication](DECISIONS.md#d91-publish-the-reviewed-revision-once) added, WSL2 ran Go 1.27.5 and Chrome 159 on the same blog and new-app checks.

| Publication on WSL2 | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 649 / 700 | 931 / 1,233 | 869 / 906 | 706 / 745 |
| New app | — | — | 558 / 598 | 561 / 608 |
| Blog unchanged | 630 / 744 | 598 / 640 | 735 / 766 | 660 / 713 |
| New app unchanged | — | — | 561 / 603 | 531 / 697 |

The second direct view edit missed the Linux limit. It took 1,233 ms including 513 ms building and 697 ms linking. All 30 edits on the unchanged repeat passed. The new app reached a saved browser reply in 6.422 and 7.388 seconds respectively.

The first attempt to demonstrate the missing review link on the older editor timed out in Chrome while switching authors during concurrent builds. The unchanged repeat reached the expected failure on SQLite, as did the separate PostgreSQL run. The publication check then passed on both engines.

## Confirming a saved draft on a phone

On a 390 × 844 viewport the review link appeared below the visible editor after saving. [The updated view](blog/app/views/drafts/index.html) shows a saved notice and one review link before the fields. [The view test](blog/app/views/drafts/index_test.go) covers new, incomplete, invalid, conflicting and cleared drafts. In Chrome 159 with phone emulation, the link was visible at 218–237 pixels from the top without scrolling. Both engines passed the standalone browser and regeneration checks.

Times are median / worst of five edits in milliseconds. The first three rows are the [first publication revision](https://github.com/tramhq/tram/commit/c7598f2325ec87cda32e4850594d0b4ed5dbcd68) before moving the link. Its four proposed-merge jobs passed. The final rows are the local checks of the revised page with Go 1.27.5.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/48995516323/job/150699649283) | 737 / 754 | 710 / 738 | 846 / 976 | 775 / 802 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/48995516236/job/150699648769) | — | — | 445 / 469 | 448 / 453 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/48995516231/job/150699648748) | 1,316 / 1,366 | 1,305 / 1,364 | 1,424 / 1,490 | 1,345 / 1,393 |
| WSL2 | 606 / 641 | 555 / 579 | 631 / 783 | 611 / 618 |
| WSL2 new app | — | — | 478 / 484 | 464 / 3,197 |
| WSL2 new app unchanged | — | — | 494 / 557 | 471 / 499 |

The new app reached a saved reply in 3.264 seconds on GitHub and 4.492 seconds locally. The fourth live view edit in the local new app took 3,197 ms including a 3,159 ms build. Repeating the failed benchmark alone passed all ten edits and reached the reply in 5.980 seconds.

## Retrying a rejected field

The last revision of [publication](https://github.com/tramhq/tram/pull/2) passed on the proposed merge and again on [main](https://github.com/tramhq/tram/commit/733db4d6b40585d2474d45d0dd108c93e64952ea). The new app reached a saved reply in 14.489 seconds on the proposed merge and 17.892 seconds on main. Each entry below gives median / worst milliseconds from five edits. Windows reports timings. The one-second limit applies to every Linux edit.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/48996604201/job/150703193783) | 485 / 500 | 457 / 472 | 521 / 530 | 493 / 500 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/48996604130/job/150703193385) | — | — | 559 / 565 | 555 / 675 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/48996604114/job/150703193217) | 1,487 / 1,534 | 1,479 / 1,498 | 1,578 / 1,606 | 1,485 / 1,516 |
| GitHub Linux on main | 533 / 547 | 518 / 527 | 592 / 631 | 546 / 570 |
| GitHub new app on main | — | — | 423 / 432 | 419 / 431 |
| WSL2 first field check | 637 / 2,761 | 600 / 634 | 634 / 697 | 576 / 590 |
| WSL2 new app | — | — | 465 / 482 | 491 / 813 |
| WSL2 unchanged | 619 / 653 | 571 / 602 | 638 / 658 | 595 / 600 |
| WSL2 new app unchanged | — | — | 469 / 485 | 469 / 713 |
| WSL2 with parent key checks | 692 / 759 | 590 / 593 | 638 / 692 | 577 / 602 |
| WSL2 new app | — | — | 518 / 538 | 486 / 510 |
| WSL2 with recorded schema guidance | 728 / 983 | 654 / 700 | 803 / 881 | 671 / 710 |
| WSL2 new app | — | — | 603 / 639 | 569 / 615 |

For [D92](DECISIONS.md#d92-retry-a-rejected-migration), the four new-app runs on WSL2 with Go 1.27.5 took 4.654, 4.543, 6.341 and 7.206 seconds to a saved reply. The first run’s second controller edit took 2,761 ms. The source write and generation both rounded to zero. Build took 2,438 ms, linking 315 ms and restart 9 ms. The unchanged repeat passed. The first check and its repeat predate the final placement of the draft review link.

**Other failures during verification.** The separate installed-app check timed out waiting for a SQLite password confirmation. An unchanged run passed that step and timed out opening the PostgreSQL sign-in page in Chrome. With its temporary directory in memory, the same check passed on both. After improving the CLI’s message for a recorded field, a SQLite test exceeded its five-second deadline acknowledging a mail delivery. The second of five unchanged repeats of that test hit the same timeout at `queue_test.go` after the worker had read the message. The other four passed. The unchanged module tests passed with a temporary directory in memory. I/O stalls were frequent during these runs. The evidence does not establish the cause of the two installed-app timeouts.

## Reviewing migration recovery

The [migration change](https://github.com/tramhq/tram/pull/3) passed all four proposed-merge jobs. A further unchanged run of both modules on disk passed SQLite and PostgreSQL, including the SQLite mail acknowledgement that previously timed out. Four focused checks across the base and the candidate passed on disk and four passed with temporary storage in memory. These were separate from the measurements below.

A disposable SQLite experiment distinguished two possible results of an acknowledgement timeout. A competing writer kept the message queued. Delaying the return from a completed delete produced the same error even though the row was gone. The latter probe used a driver wrapper. The original logs cannot tell which outcome occurred.

The [review workflow](DECISIONS.md#run-race-tests-alongside-the-blog) changes how these jobs overlap. The code and timings below come from the preceding workflow. Each cell gives the median / worst of five edits in milliseconds. The new app reached a saved reply in 3.933 seconds on the proposed merge.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/48998577458/job/150709564540) | 635 / 638 | 610 / 613 | 698 / 712 | 653 / 665 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/48998577517/job/150709564260) | — | — | 479 / 485 | 463 / 493 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/48998577500/job/150709564481) | 1,331 / 1,426 | 1,300 / 1,332 | 1,434 / 1,477 | 1,456 / 2,021 |

With the original workflow, the [reference job](https://github.com/tramhq/tram/actions/runs/48998577458/job/150709564540) took 535 seconds. Its last 162 seconds were the four race commands. Only documentation and workflow files change in the parallel run. The same app, tests and limits apply.

## Parallel review and interrupted mail

The [last serial reference job](https://github.com/tramhq/tram/actions/runs/48998577458/job/150709564540) took 535 seconds on the migration PR. The corresponding job on main took 473 seconds. On the [workflow PR](https://github.com/tramhq/tram/pull/4) the [reference job](https://github.com/tramhq/tram/actions/runs/48999772869/job/150713449890) took 353 seconds. [Race detection](https://github.com/tramhq/tram/actions/runs/48999772869/job/150713449556) took 176 seconds in parallel, including setup. All five jobs passed. The difference of 182 seconds between the two PRs compares the longest jobs, excluding time queued. The app and commands were unchanged. Runner and cache differences also affect these times.

The first two rows are the [migration merge](https://github.com/tramhq/tram/commit/52480cc3f9731bcd2e223f1bd0f49aed7e8c238d). The next three are the proposed workflow merge. The new app reached a saved reply in 12.205 seconds on the first and 13.369 seconds on the second. Times below are median / worst milliseconds over five edits.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/48999547769/job/150712720612) | 573 / 586 | 557 / 561 | 640 / 679 | 584 / 606 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/48999547747/job/150712720710) | — | — | 516 / 526 | 494 / 519 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/48999772869/job/150713449890) | 588 / 612 | 584 / 602 | 639 / 646 | 604 / 607 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/48999772702/job/150713449244) | — | — | 398 / 402 | 383 / 394 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/48999772763/job/150713449441) | 1,165 / 1,197 | 1,207 / 1,241 | 1,356 / 1,415 | 1,273 / 1,326 |
| WSL2 mail change | 602 / 631 | 582 / 602 | 661 / 705 | 620 / 629 |
| WSL2 new app | — | — | 468 / 515 | 511 / 516 |

The [mail change](DECISIONS.md#retry-mail-after-an-interrupted-read) passed all 30 edits locally on WSL2 with Go 1.27.5. The new app took 4.699 seconds to reach a saved reply. The independent read interruption and retry tests ran separately.

## Checking generated model names

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/0b3aca23ecbd2ae43ebc41b73f96910032c588cc). The next three cover [PR 5](https://github.com/tramhq/tram/pull/5) on its proposed merge. The new app reached a saved browser reply in 14.695 seconds and 12.248 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49000449565/job/150715670080) | 645 / 648 | 622 / 627 | 729 / 842 | 678 / 694 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49000449511/job/150715669358) | — | — | 523 / 529 | 517 / 593 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49000556795/job/150716020501) | 560 / 569 | 531 / 544 | 603 / 610 | 579 / 585 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49000556794/job/150716019045) | — | — | 532 / 540 | 541 / 544 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49000556872/job/150716019308) | 1,078 / 1,160 | 1,071 / 1,189 | 1,170 / 1,267 | 1,151 / 1,206 |
| WSL2 | 723 / 1,034 | 709 / 4,153 | 789 / 828 | 717 / 1,060 |
| WSL2 new app | — | — | 559 / 600 | 493 / 606 |
| WSL2 unchanged | 592 / 621 | 620 / 671 | 690 / 738 | 674 / 1,278 |
| WSL2 temporary directory in memory | 627 / 644 | 578 / 614 | 615 / 679 | 624 / 719 |
| WSL2 back on disk | 625 / 635 | 666 / 927 | 655 / 689 | 648 / 760 |

On WSL2 with Go 1.27.5, the combined mail and model changes took 5.085 seconds to the first saved reply in the new app. Three edits exceeded the Linux limit on the first blog run. Controller edit 1 took 1,034 ms, with 443 ms building, 581 ms linking and 9 ms restarting. View edit 3 took 4,153 ms, including 11 ms of generation, 3,774 ms building, 358 ms linking and 10 ms restarting. Both source writes rounded to zero. Go spent 3,511 ms between the end of the link action and the build command returning. Live view edit 4 took 1,060 ms, including a 993 ms build.

Repeating all 20 blog edits unchanged produced one miss. Live view edit 3 took 1,278 ms, including 1,060 ms building and 178 ms starting. For the next run only the temporary directory moved into memory. The Go cache stayed on disk. Those edits passed. All 20 passed again using the original temporary directory. These trials cannot attribute the slow edits to one device or one build phase.

## When a published chapter becomes private

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/992ee9ac95cdb5f26052d7fa257d1f8038a4439b). The next three cover [PR 6](https://github.com/tramhq/tram/pull/6) on its proposed merge. The new app reached a saved browser reply in 10.462 seconds and 3.895 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49001211448/job/150718147552) | 536 / 571 | 517 / 520 | 588 / 622 | 550 / 559 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49001211464/job/150718146823) | — | — | 431 / 445 | 400 / 453 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49001309191/job/150718469804) | 729 / 742 | 701 / 703 | 794 / 808 | 746 / 755 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49001308985/job/150718468599) | — | — | 468 / 482 | 500 / 518 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49001309015/job/150718469031) | 1,131 / 1,155 | 1,144 / 1,230 | 1,245 / 1,879 | 1,194 / 1,538 |

The [chapter replay](internal/check/testdata/rails/README.md#when-rails-changes-who-can-read-a-chapter) changes a sample app and its checks. The blog and its build are unchanged from PR 6. On SQLite and PostgreSQL, the local replay checked 24 addresses at each of 17 points in the handover. Those are correctness checks. The timings above measure edits to the blog and the new app.

## Where a build waits after linking

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/edb4a1b7c673f51d2c43f00a7b4e310c74ac01b5). The next three cover [PR 7](https://github.com/tramhq/tram/pull/7) on its proposed merge. The new app reached a saved browser reply in 14.538 seconds and 10.195 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49002076414/job/150720942528) | 556 / 572 | 529 / 539 | 606 / 631 | 571 / 598 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49002076489/job/150720942618) | — | — | 522 / 534 | 535 / 576 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49002186599/job/150721295388) | 532 / 539 | 468 / 485 | 560 / 568 | 520 / 524 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49002186774/job/150721295574) | — | — | 408 / 411 | 400 / 413 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49002186579/job/150721295021) | 1,194 / 1,254 | 1,192 / 1,249 | 1,300 / 1,325 | 1,279 / 1,290 |
| WSL2 first run | 630 / 776 | 703 / 1,105 | 760 / 843 | 674 / 693 |
| WSL2 new app | — | — | 497 / 520 | 479 / 640 |
| WSL2 unchanged repeat | 592 / 656 | 627 / 1,851 | 695 / 976 | 642 / 693 |
| WSL2 temporary files in memory | 595 / 632 | 547 / 562 | 695 / 756 | 641 / 736 |
| WSL2 back on disk | 593 / 618 | 544 / 563 | 625 / 637 | 613 / 652 |

On WSL2 with Go 1.27.5, a new app reached a saved browser reply in 6.670 seconds. The blog’s direct view check missed the one-second limit on both initial runs. These measurements include the [new diagnostic](DECISIONS.md#account-for-time-after-linking). All three slow source writes and all three install actions rounded to zero milliseconds.

| Direct view edit | Generation | Build excluding link | Link | Restart and HTTP | Total |
| --- | --- | --- | --- | --- | --- |
| First run, edit 2 | 12 | 600 | 482 | 11 | 1,105 |
| Repeat, edit 4 | 10 | 1,487 | 345 | 9 | 1,851 |
| Repeat, edit 5 | 775 | 260 | 381 | 9 | 1,425 |

Of the time in the build column, Go spent 6, 5 and 5 ms respectively after the link. Edit 4 of the repeat spent 1,305 ms before the first Go action. The next edit spent most of its time generating code. With the same code all 20 edits passed using an in-memory temporary directory and then all 20 passed again with the usual directory on disk. These results leave the earlier [3,511 ms wait](#checking-generated-model-names) unexplained.

## Checking the restored attachments

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/fa01230f1a6ef9f96193171fe6d2bf37b1ec5fbf). The next three cover [PR 8](https://github.com/tramhq/tram/pull/8) on its proposed merge. The new app reached a saved browser reply in 13.89 seconds and 10.497 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49002794366/job/150723251538) | 629 / 656 | 625 / 626 | 729 / 738 | 690 / 796 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49002794290/job/150723251208) | — | — | 402 / 406 | 400 / 401 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49002902339/job/150723610025) | 682 / 717 | 661 / 671 | 725 / 767 | 695 / 700 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49002902449/job/150723610021) | — | — | 372 / 382 | 402 / 412 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49002902482/job/150723609794) | 1,323 / 1,352 | 1,307 / 1,410 | 1,441 / 1,450 | 1,333 / 1,339 |
| WSL2 attachment check | 598 / 605 | 606 / 635 | 629 / 641 | 584 / 625 |
| WSL2 new app | — | — | 448 / 473 | 459 / 478 |

The [backup check](DECISIONS.md#d94-check-recorded-attachments-against-a-stopped-backup) passed all 30 local edits on WSL2 with Go 1.27.5. The new app reached a saved browser reply in 5.026 seconds. The separate backup and rollback checks ran outside those measurements.

## Starting from a public Go module

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/d13d8d2a0afa3fdc4a0a104216cb251fe1954048). The next three cover [PR 9](https://github.com/tramhq/tram/pull/9) on its proposed merge. The new app reached a saved browser reply in 4.26 seconds and 9.838 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49003619696/job/150725917710) | 679 / 688 | 654 / 674 | 753 / 771 | 725 / 734 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49003619675/job/150725916899) | — | — | 504 / 507 | 497 / 512 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49003702776/job/150726177000) | 621 / 633 | 598 / 599 | 705 / 737 | 655 / 669 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49003702750/job/150726176507) | — | — | 430 / 439 | 422 / 438 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49003702734/job/150726176518) | 1,358 / 1,390 | 1,265 / 1,386 | 1,525 / 2,489 | 1,911 / 3,558 |

The [quick start](REFERENCE.md#start-from-an-empty-directory) changes the guide. The app code here matches PR 9. The manual [installation and upgrade trials](DECISIONS.md#start-without-a-checkout) verified correctness. They ran separately from the development timings.

### How long review checks took

The [parallel jobs](DECISIONS.md#run-race-tests-alongside-the-blog) first ran on PR 4. Measure the wait from the first job’s creation to the last job’s completion across **all** workflows on each PR, including Windows. For runner time, sum the durations from start to completion for all the jobs. Each check here finished on its first attempt. The rows exclude work on main.

| PR checks | Wait in seconds, in PR order | Median wait | Median runner seconds |
| --- | --- | --- | --- |
| [1](https://github.com/tramhq/tram/pull/1/checks) to [3](https://github.com/tramhq/tram/pull/3/checks) | 563, 389, 537 | 537 s | 781 |
| [4](https://github.com/tramhq/tram/pull/4/checks) to [9](https://github.com/tramhq/tram/pull/9/checks) | 355, 344, 397, 317, 379, 366 | 360.5 s | 793 |

The median wait fell by almost three minutes while median total runner time rose by 12 seconds. The sample is small. The changes, runners and cache contents varied. Keep the race checks in parallel and watch for regressions in the full wait.

## Finishing an assigned request

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/1c758403e365449a3d417122628fb82bd5e63be4). The next three cover [PR 10](https://github.com/tramhq/tram/pull/10) on its proposed merge. The new app reached a saved browser reply in 4.617 seconds and 13.251 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49004377019/job/150728359258) | 498 / 530 | 471 / 485 | 540 / 574 | 510 / 529 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49004377021/job/150728359238) | — | — | 458 / 493 | 455 / 470 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49004541549/job/150728899639) | 549 / 566 | 525 / 530 | 598 / 613 | 571 / 590 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49004541520/job/150728899177) | — | — | 374 / 379 | 375 / 383 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49004541535/job/150728899492) | 1,413 / 1,442 | 1,370 / 1,395 | 1,566 / 1,601 | 1,461 / 1,500 |

The [assigned request](internal/check/testdata/rails/README.md#when-a-request-is-already-on-its-way) is a correctness check in the optional Rails comparison. It adds no work to the timed edits. In a separate clean copy both fixture databases passed all 17 comparisons of 24 links and both shutdown orders. One earlier reviewer run on a prototype reached the assertions and then hit the ten-second Rails container shutdown timeout. The isolated repeat exited cleanly.

## Stopping a Linux service

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/b329696b782899ec2a3f202bb36031b8274ff1a2). The next four cover [PR 11](https://github.com/tramhq/tram/pull/11) on its proposed merge. The new app reached a saved browser reply in 10.316 seconds and 3.986 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49005160144/job/150730908832) | 485 / 493 | 450 / 453 | 523 / 526 | 484 / 500 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49005160227/job/150730908451) | — | — | 372 / 381 | 377 / 383 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49005337919/job/150731473820) | 452 / 458 | 437 / 461 | 502 / 518 | 468 / 476 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49005337886/job/150731473358) | — | — | 483 / 495 | 479 / 501 |
| [GitHub Windows first attempt](https://github.com/tramhq/tram/actions/runs/49005337854/job/150731473058) | 1,348 / 1,361 | 1,397 / 1,409 | 1,519 / 1,554 | first save failed |
| [GitHub Windows repeat](https://github.com/tramhq/tram/actions/runs/49005337854/job/150733071195) | 1,148 / 1,205 | 1,072 / 1,347 | 1,190 / 1,326 | 1,126 / 1,162 |
| WSL2 | 723 / 784 | 646 / 712 | 655 / 666 | 690 / 887 |
| WSL2 new app | — | — | 515 / 1,046 | 482 / 550 |
| WSL2 new app unchanged | — | — | 521 / 787 | 574 / 864 |

On WSL2 with Go 1.27.5 the [shutdown change](DECISIONS.md#d95-finish-a-reply-when-a-linux-service-stops) passed all 20 blog edits. A new app reached its first saved reply in 18.683 seconds. Its second controller edit took 1,046 ms. The write rounded to zero and the Go build accounted for 1,023 ms. An unchanged repeat from another empty directory reached the reply in 5.129 seconds and passed all ten edits. These timings cannot identify a storage device as the cause.

**Windows.** The first attempt on PR 11 failed when replacing the view. Only that job ran again on the same merge. The second attempt passed. In a paced NTFS trial, one of 100 saves failed with the original watcher. A prototype that waited for file notifications failed six. The trial counted replacements and attempts to regenerate an app with a missing schema. Each attempt stopped before compilation. The hosted log cannot identify which process held the file. The watcher and benchmark are unchanged.

## Following a running build

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/48abc44539c66f098d36736841d1bb0b07c670d4). The next three cover [PR 12](https://github.com/tramhq/tram/pull/12) on its proposed merge. The new app reached a saved browser reply in 12.357 seconds and 10.631 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49006187573/job/150734222457) | 491 / 500 | 479 / 500 | 532 / 542 | 495 / 510 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49006187424/job/150734221668) | — | — | 528 / 563 | 528 / 539 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49008397350/job/150741356745) | 555 / 560 | 519 / 531 | 603 / 622 | 554 / 599 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49008397502/job/150741356513) | — | — | 395 / 410 | 386 / 451 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49008397908/job/150741358686) | 1,358 / 1,434 | 1,277 / 1,284 | 1,420 / 1,490 | 1,413 / 2,167 |
| WSL2, unchanged main | — | — | 917 / 1,630 | 781 / 1,182 |
| WSL2, opt-in trace | — | — | 882 / 1,086 | 832 / 2,555 |
| WSL2, regular checks | 746 / 985 | 614 / 753 | 831 / 2,804 | 634 / 1,274 |
| WSL2, new app | — | — | 1,462 / 2,067 | 830 / 1,586 |
| WSL2, unchanged repeat | 755 / 838 | 638 / 722 | 900 / 1,112 | 717 / 2,748 |
| WSL2, new app repeat | — | — | 591 / 631 | 875 / 1,265 |
| WSL2, temporary directory in memory | 819 / 892 | 643 / 961 | 851 / 981 | 881 / 2,594 |
| WSL2, new app with the same setting | — | — | 525 / 544 | 581 / 767 |

**Regular checks on WSL2.** All ten direct edits passed on both attempts. On the first, the fifth live controller save took 2,804 ms and view four took 1,274 ms (builds of 2,766 and 1,249 ms). The fresh app reached a saved reply in 6.770 seconds. All five controller saves missed at 2,067 / 1,462 / 1,315 / 1,406 / 1,503 ms, then the first two views at 1,586 and 1,041 ms. Each missed build itself exceeded a second. On an unchanged repeat, controller four and view five in the blog took 1,112 and 2,748 ms (builds of 1,073 and 2,708 ms). The new app saved its reply in 5.402 seconds. Only its second view missed, at 1,265 ms with 1,226 ms building.

**Between the two attempts.** In four more live trials the first two traced runs peaked at 863 and 919 ms. Then an ordinary run missed on controller saves one to four at 1,071 / 1,061 / 3,178 / 1,555 ms. Each write rounded to zero. A process sampler lost track of the build process on the first run. After correcting it, the fourth run matched ten traced builds. All edits passed, worst 860 ms. The sampler observed Go waiting on file metadata but saw no missed edit. These runs cannot tie the ordinary misses to a particular disk, process or compiler phase.

For one last comparison the temporary directory alone moved to memory. The first live view took 2,594 ms (2,558 ms building) and the other 29 edits passed. The new app saved its reply in 4.126 seconds. The Go cache stayed on disk. Leave normal temporary storage and the budget unchanged.

On unchanged [public main](https://github.com/tramhq/tram/commit/7a475558b49457a10bf77531ac4dd6df44e729e3), Linux controller saves four and five took 1,437 and 1,630 ms. The first view took 1,182 ms. The readiness log shows builds of 1,404, 1,594 and 1,138 ms in order. All three writes rounded to zero. During other builds an earlier, separate baseline missed on all five controllers (1,069 / 2,254 / 1,125 / 1,206 / 1,015) and the first three views (3,016 / 1,174 / 1,797).

The new diagnostic caught a view edit of 2,555 ms. Go spent 66 ms before its first action, 2,018 ms from that action to linking, 438 ms in the link and 6 ms afterward. The two adjacent edits spent 270 and 297 ms between first action and link. A controller edit took 1,086 ms with the same breakdown at 121 / 481 / 445 / 6. Both source writes rounded to zero. A 1.53 ms clock discrepancy on the 841 ms controller repair suppressed its breakdown and failed the diagnostic. No earlier miss can be assigned to a particular build phase from these numbers.

**Development trials.** The first prototype stopped on its second controller save after a clock discrepancy. Its first took 1,388 ms (124 / 783 / 436 / 6 in the build). A second prototype continued after diagnostic failures. The first four controller saves took 1,255 / 1,102 / 1,154 / 1,336 ms. Every view passed. Both prototypes included diagnostic writes. The final version keeps the executable in its normal temporary location.

**Deliberate delays.** An independent local trial inserted 1,050 ms before Go started, inside the linker and after the command on controller saves one, two and five. The original check saw 1,888 / 1,846 / 2,194 ms and an unforced 1,047 ms on view two. It had no build breakdown. Both trace trials also delayed the other saves by 650 ms and changed or removed some graphs to check the failure paths. Every delayed save failed the budget.

| Trial | Controller saves in order (ms) | View saves in order (ms) | Time in the three delayed intervals (ms) |
| --- | --- | --- | --- |
| Prototype | 1,911 / 1,935 / 1,616 / 1,481 / 2,047 | 1,519 / 1,370 / 1,551 / 1,903 / 2,055 | 1,115 / 1,449 / 1,088 |
| Final | 4,533 / 2,768 / 1,557 / 1,499 / 1,991 | 1,407 / 1,681 / 1,538 / 1,457 / 1,642 | 1,133 / 1,511 / 1,090 |

The first build in the last row also spent 2,902 ms in the linker without an intentional delay there. The check refused stale, missing and malformed records and duplicate links. Removing the third graph after a successful build still let the new page load and both recoveries complete. Corrupting only the optional install kept the link breakdown. Five ordinary development builds used no graph flag.

## Finding a title

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/7a475558b49457a10bf77531ac4dd6df44e729e3). The next three cover [PR 13](https://github.com/tramhq/tram/pull/13) on its proposed merge. The new app reached a saved browser reply in 3.798 seconds and 4.418 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49009032216/job/150743428173) | 584 / 594 | 557 / 567 | 634 / 666 | 605 / 609 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49009032329/job/150743428391) | — | — | 455 / 489 | 453 / 472 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49013299640/job/150757482851) | 660 / 711 | 616 / 628 | 718 / 728 | 676 / 686 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49013299600/job/150757482969) | — | — | 435 / 442 | 439 / 451 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49013299595/job/150757482580) | 1,342 / 1,437 | 1,296 / 1,391 | 1,909 / 3,286 | 1,482 / 1,555 |
| WSL2, title search | 1,474 / 3,306 | 883 / 989 | 729 / 884 | 753 / 843 |
| WSL2, new app | — | — | 540 / 622 | 570 / 625 |
| WSL2, unchanged repeat | 767 / 1,044 | 660 / 851 | 694 / 703 | 639 / 682 |
| WSL2, temporary directory in memory | 675 / 767 | 660 / 688 | 698 / 3,334 | 638 / 643 |

Three direct controller saves missed on the first run. The first took 2,012 ms, with 1,503 ms between Go’s first action and linking. The second took 3,306 ms with 1,688 ms in that interval and 1,541 ms linking. On the fifth, the source write alone took 700 of 1,474 ms. All ten live saves passed. The new app saved a browser reply in 7.177 seconds.

Repeating the 20 blog edits unchanged, only controller one missed at 1,044 ms. Go took 227 ms before the first action, 420 ms from there to link, 381 ms linking and 5 ms after linking. Changing only the temporary directory gave one different miss. The fifth live controller save took 3,334 ms with a 3,308 ms build. Its source write rounded to zero. Keep the ordinary storage locations. [Additional Linux trials](https://github.com/tramhq/tram/pull/13) measured how much tracing itself can cost.

## Finding an action

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/70c640346ecad72f7c55ebb9fb0b1fe45ffa894d). The next three cover [PR 14](https://github.com/tramhq/tram/pull/14) on its proposed merge. The new app reached a saved browser reply in 15.598 seconds and 12.686 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49014007804/job/150759725551) | 679 / 706 | 662 / 674 | 726 / 757 | 696 / 700 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49014007982/job/150759726063) | — | — | 353 / 453 | 349 / 353 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49014872536/job/150762501360) | 624 / 635 | 607 / 623 | 687 / 697 | 653 / 664 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49014872576/job/150762501626) | — | — | 574 / 600 | 550 / 577 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49014872498/job/150762501203) | 1,364 / 1,480 | 1,326 / 1,469 | 1,436 / 1,546 | 1,381 / 1,471 |
| WSL2 blog | 623 / 676 | 612 / 619 | 675 / 720 | 655 / 672 |
| WSL2 new app | — | — | 1,478 / 3,253 | 1,443 / 2,150 |
| WSL2 new app, unchanged repeat | — | — | 523 / 541 | 515 / 536 |

The local benchmark listed the nested reply action and permitted field before migration. It saved a browser reply in 4.91 seconds. The first controller save took 527 ms. The next four took 3,253, 1,557, 1,279 and 1,478 ms. The five view saves took 1,227, 1,715, 1,415, 2,150 and 1,443 ms. All nine missed the budget. The slow saves reached generation in 8–31 ms, with the writes rounding to zero, and took 2–18 ms from swap to HTTP. The delay fell between those marks. The route listing ran once, before any edits.

The unchanged repeat reached the saved reply in 6.345 seconds. All ten saves passed. The difference leaves the WSL2 stalls unresolved.

## Closing replies

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/6f5281175f7bdd3b75376314644df80d9057cad7). The next three cover [PR 15](https://github.com/tramhq/tram/pull/15) on its proposed merge. The new app reached a saved browser reply in 10.712 seconds and 11.996 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49015794066/job/150765476586) | 738 / 746 | 721 / 725 | 829 / 852 | 788 / 830 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49015793977/job/150765475971) | — | — | 503 / 505 | 507 / 517 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49016520478/job/150767839647) | 546 / 564 | 554 / 571 | 623 / 651 | 577 / 596 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49016520580/job/150767840495) | — | — | 479 / 532 | 466 / 490 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49016520475/job/150767839953) | 1,327 / 1,371 | 1,267 / 1,309 | 1,421 / 1,447 | 1,354 / 1,376 |
| WSL2 first browser fix | 722 / 761 | 667 / 907 | 698 / 2,958 | 679 / 726 |
| WSL2 live repeat | — | — | 697 / 1,532 | 688 / 1,149 |
| WSL2 new app | — | — | 594 / 948 | 518 / 554 |
| WSL2 with the previous browser script | 739 / 1,264 | 640 / 676 | 700 / 830 | 648 / 909 |
| WSL2 controller repeat | 694 / 797 | — | — | — |
| WSL2 new app | — | — | 521 / 569 | 510 / 2,579 |
| WSL2 new app, repeat | — | — | 571 / 678 | 538 / 620 |

**Local trials.** The first fix changed the browser script. Live controller saves one and four missed at 1,105 and 2,958 ms. The corresponding builds took 1,066 and 2,922 ms. An unchanged live repeat missed on controller four and view two at 1,532 and 1,149 ms, with builds of 1,498 and 1,098 ms. All ten fresh-app edits passed. Its saved reply took 5.241 seconds.

The [final approach](DECISIONS.md#d98-close-replies-without-losing-a-draft) works with the previous script. The second and third direct controller edits took 1,264 and 1,058 ms, with 528 and 644 ms before the link and 726 and 403 ms in it. All ten live blog edits passed. The new app saved a reply in 4.723 seconds. Its first view edit took 2,579 ms, of which the source write and rename alone took 2,079 ms. That missed the limit before Tram could rebuild. The unchanged repeat of the direct controller edits and fresh app passed all 15 saves. The new app reached a saved browser reply in 10.173 seconds. A slow file operation explains one miss. The underlying cause and the varying build time remain open.

## Moving the live check

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/fdb0213af5d4407f8f70e704d58c66370dc9250e). The next three cover [PR 16](https://github.com/tramhq/tram/pull/16) on its proposed merge. The new app reached a saved browser reply in 15.421 seconds and 12.208 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49017124198/job/150769768395) | 661 / 702 | 641 / 646 | 739 / 776 | 695 / 708 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49017124179/job/150769768389) | — | — | 356 / 378 | 357 / 368 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49017961653/job/150772492682) | 657 / 664 | 635 / 639 | 727 / 754 | 696 / 723 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49017961654/job/150772492302) | — | — | 467 / 491 | 443 / 465 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49017961689/job/150772492225) | 1,219 / 1,755 | 1,211 / 1,329 | 1,339 / 1,910 | 1,193 / 1,304 |
| WSL2 blog, separate study | — | — | 650 / 712 | 630 / 1,266 |
| WSL2 new app, separate study | — | — | 484 / 497 | 472 / 485 |
| WSL2 blog, second pass | — | — | 675 / 792 | 640 / 662 |
| WSL2 new app, second pass | — | — | 473 / 481 | 480 / 511 |

The job change leaves the CLIs and apps as tested for [closing replies](#closing-replies). In a separate local study of those sources, time the write and rename separately in the live check. Read Linux system-wide full I/O pressure totals before and after each edit and collect child CPU and elapsed build times. Keep the ordinary budget, builds and temporary directories. Two passes in the same order reached the new app’s saved reply in 4.737 and 8.557 seconds.

One of 40 saves missed. On the fifth blog view edit the direct write took 404 ms with no rename. The Go command took 829 ms against a 603 ms median for the ten view edits. User CPU was 878 ms against 856 ms. The system-wide full I/O counter advanced by 502 ms against a 1.4 ms median. These intervals overlap. This supports investigating storage waits. It cannot identify a particular drive. One passing 609 ms controller save lacked a matching breakdown. The instrumentation stayed in the disposable copy.

**Why try a different split?** Following the [same method](#how-long-review-checks-took), compare all jobs on [PR 4](https://github.com/tramhq/tram/pull/4/checks) through [PR 16](https://github.com/tramhq/tram/pull/16/checks). Exclude [PR 11](https://github.com/tramhq/tram/pull/11/checks) from this comparison because Windows needed a retry. The 12 remaining waits in order were 355, 344, 397, 317, 379, 366, 330, 332, 380, 356, 317 and 380 seconds. Median wait was 355.5 seconds with 783 seconds of total runner time at the median.

The median reference job took 353.5 seconds, including a median of 84 seconds on Phase 3. The median race job took 163.5 seconds. Subtracting each Phase 3 step from the reference finish time, adding it to the race finish time and checking which of all five jobs finishes last projects a median wait of 284 seconds. This assumes identical start times and step costs. It does not account for extra compilation. Compare the [new split](DECISIONS.md#check-live-replies-after-the-race-detector) with this baseline after several PRs.

## Reading Rails timestamps

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/5f151471ea6f2bb7c4ae94929a26fac9070cece6). The next three cover [PR 17](https://github.com/tramhq/tram/pull/17) on its proposed merge. The new app reached a saved browser reply in 16.313 seconds and 4.022 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49018654631/job/150774722360) | 475 / 500 | 464 / 465 | 509 / 514 | 504 / 508 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49018654670/job/150774722052) | — | — | 373 / 386 | 374 / 381 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49019304382/job/150776854513) | 663 / 665 | 639 / 665 | 732 / 784 | 725 / 750 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49019304300/job/150776853889) | — | — | 492 / 539 | 486 / 583 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49019304470/job/150776854265) | 1,571 / 1,727 | 1,320 / 1,403 | 1,259 / 1,652 | 1,166 / 1,426 |
| WSL2 blog | 629 / 704 | 574 / 586 | 626 / 640 | 616 / 653 |
| WSL2 new app | — | — | 467 / 493 | 472 / 488 |

The local archive change reached a saved reply in 4.853 seconds. All 30 local edits passed on the first run. No generator, driver or migration changed.

PR 17 was the first run with Phase 3 after the race detector. All five jobs finished in 287 seconds from the earliest job creation and used 803 seconds of combined runner time. Phase 3 took 98 seconds. Compare several more runs with the baseline before judging the change.

## Giving a post back to Rails

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/37e516fcbd20bff7d5cb676c5dab9d871df93b0f). The next three cover [PR 18](https://github.com/tramhq/tram/pull/18) on its proposed merge. The new app reached a saved browser reply in 10.104 seconds and 3.889 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49019889641/job/150778726678) | 665 / 671 | 644 / 653 | 743 / 749 | 699 / 706 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49019889667/job/150778726808) | — | — | 445 / 459 | 447 / 469 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49020464778/job/150780620092) | 507 / 514 | 482 / 498 | 544 / 572 | 517 / 534 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49020464749/job/150780619951) | — | — | 440 / 444 | 423 / 442 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49020464711/job/150780619490) | 1,383 / 1,410 | 1,371 / 1,483 | 1,559 / 4,183 | 1,412 / 1,542 |
| WSL2 blog | 628 / 655 | 603 / 661 | 663 / 714 | 624 / 632 |
| WSL2 new app | — | — | 461 / 558 | 470 / 486 |

The local title replay change reached a saved browser reply in 5.286 seconds. All 30 WSL2 edits passed on the first run. The editor is a separate command under blog test data. The optional Rails experiments run independently of the timed development loop.

All five jobs for PR 18 finished in 244 seconds with 739 combined runner seconds. Windows completed its correctness checks. Its slowest running controller edit took 4,183 ms.

## Starting with a reader

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/4e94b94590c30a6c5379da9263c995ea0132125f). The next three cover [PR 19](https://github.com/tramhq/tram/pull/19) on its proposed merge. The new app reached a saved browser reply in 12.951 seconds and 4.331 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49020936026/job/150782149389) | 509 / 531 | 504 / 536 | 593 / 618 | 519 / 526 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49020936063/job/150782148979) | — | — | 439 / 487 | 425 / 485 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49021466241/job/150783861054) | 429 / 437 | 416 / 421 | 471 / 480 | 450 / 455 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49021466349/job/150783861272) | — | — | 572 / 575 | 561 / 597 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49021466305/job/150783861002) | 1,573 / 1,607 | 1,531 / 1,570 | 1,634 / 1,668 | 1,572 / 1,694 |
| WSL2 blog before the final diagnostic | 601 / 659 | 611 / 660 | 662 / 700 | 643 / 711 |
| WSL2 new app before the final diagnostic | — | — | 502 / 532 | 515 / 562 |
| WSL2 blog | 656 / 824 | 632 / 653 | 666 / 1,065 | 690 / 762 |
| WSL2 new app | — | — | 480 / 535 | 483 / 914 |
| WSL2 blog, unchanged live repeat | — | — | 681 / 2,404 | 680 / 991 |

The new app saved a browser reply in 4.492 seconds before the last wording change. It took 5.407 seconds after the generator clarified who should migrate a missing table. The fourth live controller edit missed. The file write rounded to zero, generation took 7 ms, Go took 1,017 ms and startup took 8 ms. On the unchanged repeat, live controller edit 3 took 2,404 ms, including 2,356 ms in Go. Each run recovered after broken edits. The change between the two versions was an error message and its tests. A difference between two runs is insufficient to attribute the pauses to that change.

On PR 19 the last of five jobs finished after 268 seconds. Combined runner time was 778 seconds.

### Does moving both the Go cache and the working files help?

On the same reader sources, run the stock live blog check with three placements. A uses the normal populated Go cache and temporary directory. B uses a fresh private cache and temporary directory on disk. C puts both private directories in memory. Set only `GOCACHE` and `TMPDIR` for each invocation. Each check migrates its own blog, times five controller and five view saves through HTTP and exercises recovery. Run one complete check in each placement to warm it, then measure in order ABC, BCA, CAB, CBA, BAC and ACB. All 30 warmup edits passed. The warmup times include the entire check and start with unequal caches.

| Placement | Warmup seconds | Controller median / worst ms | View median / worst ms | Missed edits |
| --- | ---: | ---: | ---: | ---: |
| A, usual | 11.74 | 691 / 929 | 646.5 / 962 | 0 of 60 |
| B, private disk | 42.15 | 722 / 1,187 | 664.5 / 782 | 3 of 60 |
| C, private memory | 29.55 | 730 / 1,190 | 669.5 / 1,043 | 2 of 60 |

| Block and edit | Total ms | Save to generation | Generate | Build | Start | Swap | HTTP |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 C view 4 | 1,043 | 19 | 7 | 1,003 | 8 | 0 | 6 |
| 2 C controller 2 | 1,190 | 12 | 9 | 1,154 | 12 | 0 | 3 |
| 3 B controller 2 | 1,187 | 32 | 8 | 1,129 | 12 | 0 | 6 |
| 5 B controller 3 | 1,149 | 28 | 7 | 1,102 | 8 | 0 | 4 |
| 6 B controller 4 | 1,001 | 7 | 8 | 797 | 52 | 0 | 137 |

All recovery checks passed. The two runs with the largest increases in system-wide I/O pressure passed every edit. Both private setups still missed the deadline. The ordinary setup missed earlier on these same sources. Keep the default directories. This comparison does not identify a single cause.

## Getting help in the app

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/f4129eac4dfc84f47406f495b7d357a692b9d5ae). The next three cover [PR 20](https://github.com/tramhq/tram/pull/20) on its proposed merge. The new app reached a saved browser reply in 6.047 seconds and 11.621 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49021988113/job/150785558947) | 665 / 677 | 645 / 694 | 725 / 762 | 691 / 696 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49021988056/job/150785558119) | — | — | 516 / 523 | 505 / 507 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49022695051/job/150787840938) | 625 / 634 | 599 / 612 | 682 / 694 | 648 / 656 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49022695146/job/150787841556) | — | — | 528 / 530 | 512 / 516 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49022695047/job/150787840873) | 1,382 / 1,395 | 1,329 / 1,385 | 1,478 / 1,483 | 1,399 / 1,406 |
| WSL2 blog | 779 / 1,074 | 675 / 724 | 819 / 866 | 902 / 4,464 |
| WSL2 new app | — | — | 521 / 585 | 484 / 524 |
| WSL2 blog in isolation | 705 / 751 | 731 / 832 | 774 / 826 | 665 / 735 |

The WSL2 new app saved its first reply in 8.921 seconds. The first blog trial overlapped an independent migration check. A direct controller edit took 1,074 ms with 614 ms in the linker. A live HTML save took 4,464 ms. Its write rounded to zero. The development log showed 54 ms generating code and 4,368 ms building. All 20 blog edits passed on the unchanged repeat in isolation. Neither run establishes the cause of the two misses.

On [the first push run](https://github.com/tramhq/tram/actions/runs/49023290841/job/150789785751) the race checks passed. In the SQLite development server a blank reply reached 422, then Chrome reported a failed fetch. The proxy logged a closed connection during the response. The original form stayed in place for five seconds. [Only the failed job ran again](https://github.com/tramhq/tram/actions/runs/49023290841/job/150792331323), on the same commit. It passed both database engines, both cache modes and container replacement. A deliberately truncated 422 reproduced the browser result locally. We could not establish the cause of the original closure.

Two local repeats of the unmodified SQLite live check passed. A third failed earlier in the standalone binary with a pending POST and a slow posts index. An independent trial using temporary storage in memory completed 108 blank submissions from 18 fresh sets of three browser sessions on the development server. Those observations describe different failures. A pending POST does not explain losing the body of a 422.

## Diagnosing a controller failure

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/a55f8844d89beb48c2dd82f460695e95a72912ea). The next three cover [PR 21](https://github.com/tramhq/tram/pull/21) on its proposed merge. The new app reached a saved browser reply in 15.847 seconds and 13.078 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49023290841/job/150792333722) | 681 / 685 | 666 / 688 | 749 / 775 | 690 / 699 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49023290796/job/150789785510) | — | — | 388 / 394 | 389 / 399 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49024923817/job/150795101972) | 690 / 722 | 664 / 666 | 762 / 772 | 713 / 740 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49024923885/job/150795102031) | — | — | 510 / 521 | 506 / 512 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49024923880/job/150795101902) | 1,273 / 1,357 | 1,220 / 1,247 | 1,344 / 1,373 | 1,262 / 1,283 |
| WSL2 blog | 651 / 688 | 634 / 680 | 728 / 733 | 642 / 662 |
| WSL2 new app | — | — | 556 / 1,964 | 538 / 558 |
| WSL2 new app, unchanged | — | — | 551 / 627 | 550 / 689 |

On WSL2 the new app saved its first browser reply in 6.412 seconds. The first live controller edit took 1,964 ms. Writing the temporary file and renaming it over the controller took 1,400 ms of that. Generation began 1,406 ms after the start of the save. Repeating the new app benchmark unchanged reached the saved reply in 5.060 seconds. All ten saves passed on that run.

[The earlier failed 422](#getting-help-in-the-app) prompted a check with a disposable proxy on SQLite. Returning only part of the invalid reply produced the same browser state. Chrome reported incomplete chunked encoding in that trial and a length mismatch when a second trial advertised a fixed response length. Canceling the fetch intentionally after the headers gave a separate cancellation signal. The new diagnostic distinguishes these cases if Chrome has already reported a failure. It can still show a pending request. The original connection closure remains unexplained.

### Review time after moving Phase 3

Measure all five checks from the first job’s creation to the final completion, [as before](#how-long-review-checks-took). Each row describes one proposed merge. Times are seconds. Runner time is the sum of job durations. The race job includes Phase 3.

| PR | Reference | Race job | Phase 3 within it | Windows | Full wait | Runner time |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [17](https://github.com/tramhq/tram/pull/17/checks) | 284 | 265 | 98 | 191 | 287 | 803 |
| [18](https://github.com/tramhq/tram/pull/18/checks) | 241 | 233 | 80 | 204 | 244 | 739 |
| [19](https://github.com/tramhq/tram/pull/19/checks) | 247 | 266 | 86 | 207 | 268 | 778 |
| [20](https://github.com/tramhq/tram/pull/20/checks) | 287 | 315 | 102 | 201 | 318 | 864 |
| [21](https://github.com/tramhq/tram/pull/21/checks) | 306 | 226 | 80 | 192 | 309 | 795 |
| Median | 284 | 265 | 86 | 201 | 287 | 795 |

Compared with [12 earlier runs](#moving-the-live-check), the median wait fell from 355.5 to 287 seconds. Median total runner time rose from 783 to 795 seconds. Windows finished before the last Linux check every time. Keep the split. Five changes on different runners cannot establish the cause or predict a cold run. This measures review time only. The [retry on main](#getting-help-in-the-app) happened after the merge.

## Saving a post privately

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/de73e012e08f403bbf1ba27facd81a63d1471747). The next three cover [PR 22](https://github.com/tramhq/tram/pull/22) on its proposed merge. The new app reached a saved browser reply in 3.895 seconds and 12.207 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49025461574/job/150796834735) | 725 / 746 | 708 / 726 | 817 / 835 | 806 / 924 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49025461557/job/150796834774) | — | — | 463 / 489 | 438 / 456 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49025625503/job/150797346075) | 699 / 711 | 678 / 686 | 799 / 806 | 763 / 783 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49025625453/job/150797346345) | — | — | 500 / 512 | 498 / 510 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49025625450/job/150797345910) | 1,300 / 1,489 | 1,300 / 1,355 | 1,411 / 1,476 | 1,332 / 1,398 |
| WSL2 blog | 757 / 763 | 661 / 737 | 708 / 751 | 703 / 723 |
| WSL2 new app | — | — | 563 / 623 | 587 / 827 |

The WSL2 app reached a saved reply in 6.981 seconds. All 30 edits passed. Moving the account form into its own partial changed which generated file the rename test found first. The original assertion expected `articles/index_gen.go`. It now checks the exact path `articles/account_gen.go` along with the package mismatch, recovery message and unchanged files. The clean suite passed, including all 24 generated targets in the broken-controller recovery. [Chrome](internal/check/bookmarks.go) also checked the two accounts on both databases.

## Stopping while a spare connection is open

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/06dae55138e2b3be5b33bd708c0b0802952d64ae). The next three cover [PR 23](https://github.com/tramhq/tram/pull/23) on its proposed merge. The new app reached a saved browser reply in 3.233 seconds and 4.405 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49026220634/job/150799235627) | 651 / 667 | 617 / 639 | 729 / 735 | 697 / 705 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49026220564/job/150799235169) | — | — | 383 / 405 | 376 / 425 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49026504332/job/150801984977) | 664 / 675 | 665 / 675 | 736 / 739 | 705 / 715 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49026504283/job/150800162407) | — | — | 550 / 554 | 536 / 552 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49026504339/job/150800162530) | 1,337 / 1,354 | 1,336 / 1,357 | 1,449 / 1,484 | 1,375 / 1,471 |
| WSL2 blog | 640 / 686 | 629 / 664 | 779 / 970 | 833 / 891 |
| WSL2 new app | — | — | 584 / 609 | 647 / 821 |

All 30 WSL2 edits passed. A new app reached the saved reply in 5.501 seconds.

[The first run on PR 23](https://github.com/tramhq/tram/actions/runs/49026504332/job/150800185469) failed in the SQLite SIGTERM check before timing began. The command received a 303. The process exited with a deadline error. [The unchanged reference job](https://github.com/tramhq/tram/actions/runs/49026504332/job/150801984977) passed on repeat, including restart on both databases.

On the preceding merge a deliberate spare connection reproduced the same failure. In a separate local trial, delivering a login response’s headers before releasing its body led the HTTP client to dial a spare that never sent a request. The redirect took about 2 ms after SIGTERM. The process failed after 5,003 ms. With [the pending connection change](DECISIONS.md#d106-stop-with-an-unused-connection-open), another such trial closed the spare within 2 ms, received the redirect within 3 ms, exited successfully within 11 ms and found the reply once on restart. No comparable trace exists for the hosted failure. The new Linux check holds a spare connection open on every run.

## Checking an older app before migration

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/bb5bc1a4cecb17b1cfac17dd0080c045e2e12a2f). The next three cover [PR 24](https://github.com/tramhq/tram/pull/24) on its proposed merge. The new app reached a saved browser reply in 9.704 seconds and 3.884 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49027628551/job/150803822878) | 795 / 822 | 781 / 810 | 891 / 919 | 877 / 900 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49027628436/job/150803822337) | — | — | 359 / 365 | 358 / 378 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49027756161/job/150806098925) | 564 / 568 | 558 / 563 | 611 / 640 | 600 / 619 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49027756262/job/150804220072) | — | — | 501 / 513 | 497 / 642 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49027756162/job/150804219470) | 1,142 / 1,157 | 1,174 / 1,198 | 1,205 / 1,235 | 1,183 / 1,220 |
| WSL2 blog before shutdown change | 662 / 673 | 679 / 828 | 683 / 704 | 658 / 707 |
| WSL2 new app before shutdown change | — | — | 534 / 607 | 523 / 523 |
| WSL2 blog | 831 / 1,184 | 727 / 805 | 830 / 1,011 | 713 / 784 |
| WSL2 new app | — | — | 527 / 551 | 500 / 614 |
| WSL2 blog unchanged repeat | 692 / 890 | 669 / 768 | 749 / 1,145 | 698 / 705 |

[The first reference run](https://github.com/tramhq/tram/actions/runs/49027756161/job/150804219819) passed both SIGTERM checks. Its controller, view, live controller and live view timings were 495 / 509, 488 / 527, 528 / 543 and 517 / 619 ms. The first browser check then reached the 25-second deadline during Chrome startup, before navigating to the post. Sign-in, recovery and attachment checks in Chrome passed on the same runner. The [unchanged repeat](https://github.com/tramhq/tram/actions/runs/49027756161/job/150806098925) passed. The startup delay is unexplained.

The two WSL2 new apps saved their replies in 6.182 and 5.976 seconds. The preliminary migration check preceded the spare connection fix. With both changes, the first direct controller edit missed by 184 ms, including 691 ms from the first build action to linking and 405 ms linking. The fourth live controller edit took 1,011 ms with 8 ms generating, 765 ms building and 219 ms starting. On the unchanged repeat the third live controller edit took 1,145 ms with 9 ms generating, 1,101 ms building and 9 ms starting. Each slow save failed the check. All three writes rounded to zero milliseconds.

## Keeping Rails title history

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/7cd95c9aff33e905bb618c0c4edbbfea829cb096). The next three cover [PR 25](https://github.com/tramhq/tram/pull/25) on its proposed merge. The new app reached a saved browser reply in 3.818 seconds and 4.106 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49028855194/job/150807767961) | 674 / 681 | 665 / 675 | 724 / 729 | 702 / 749 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49028855108/job/150807767651) | — | — | 495 / 498 | 499 / 539 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49028975332/job/150808155426) | 554 / 563 | 550 / 564 | 601 / 614 | 582 / 595 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49028975357/job/150808155695) | — | — | 429 / 441 | 427 / 434 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49028975370/job/150808155287) | 1,158 / 1,193 | 1,146 / 1,181 | 1,246 / 1,303 | 1,186 / 1,294 |
| WSL2 blog | 655 / 1,144 | 651 / 670 | 810 / 1,485 | 664 / 952 |
| WSL2 new app | — | — | 525 / 537 | 552 / 3,037 |
| WSL2 blog unchanged repeat | 662 / 669 | 650 / 706 | 696 / 715 | 635 / 843 |
| WSL2 new app unchanged repeat | — | — | 511 / 567 | 575 / 920 |

On WSL2 the fourth direct controller save took 1,144 ms including 738 ms from first build action to link and 332 ms linking. The second live controller save took 1,485 ms with 1,447 ms building. The fifth live view edit in a new app took 3,037 ms with 3,006 ms building. Another compiler probe overlapped initial setup. The full unchanged repeat passed all 30 saves. The new app reached a saved browser reply in 4.600 seconds on the first run and 4.513 seconds on the repeat. All slow saves failed their checks.

### Does skipping the Git revision help a larger checkout?

An earlier WSL2 trial ran the same live edit check with Go 1.27.5 on two local Git repositories. One held 449 tracked files. The other also held 16,000 short files outside the app. Compare normal builds with a temporary `-buildvcs=false` flag in the dev child. Eight sessions in both orders included broken build recovery. Each result covers ten controller and ten view saves.

| Checkout | Normal median / worst (ms) | Without Git stamp (ms) |
| --- | --- | --- |
| Small | 721 / 917 | 682 / 776 |
| Extra files | 687 / 2,410 | 680 / 865 |

A single large-checkout view edit took 2,410 ms, including 2,367 ms in the build. The trial does not isolate the cause. The larger checkout’s controller median actually rose by 9 ms without stamping. In a separate generated app, dropping the stamp removed the running binary’s revision, commit time and dirty flag. Keep the default. The test added files to Git without increasing the Go build graph.

## Changing a URL without changing its model

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/f1bca0dac6da42c7188ff8b5574164f1a41d3013). The next three cover [PR 26](https://github.com/tramhq/tram/pull/26) on its proposed merge. The new app reached a saved browser reply in 4.461 seconds and 3.731 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49029504778/job/150809866905) | 590 / 640 | 572 / 589 | 647 / 673 | 629 / 630 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49029504825/job/150809867177) | — | — | 477 / 487 | 491 / 528 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49029617661/job/150810232495) | 476 / 484 | 462 / 476 | 505 / 508 | 501 / 516 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49029617536/job/150810231647) | — | — | 468 / 482 | 474 / 480 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49029617610/job/150811425762) | 1,529 / 1,571 | 1,526 / 1,578 | 1,658 / 1,679 | 1,551 / 1,622 |
| WSL2 blog | 698 / 792 | 648 / 673 | 738 / 779 | 702 / 713 |
| WSL2 new app | — | — | 522 / 573 | 577 / 960 |

[The first Windows job](https://github.com/tramhq/tram/actions/runs/49029617610/job/150810232318) served all 20 edits. Timings were 984 / 1,008, 970 / 1,043, 1,043 / 1,067 and 974 / 1,006 ms. After the measured edits, removing the renamed view returned a sharing violation. The test stopped before checking recovery. A separate Windows experiment reproduced the violation with a file held open like the source watcher. The hosted log cannot identify which process had the file open. [Repeating the Windows job](https://github.com/tramhq/tram/actions/runs/49029617610/job/150811425762) on the same commit verified the rename, deletion, diagnostic and recovery.

A WSL2 new app saved its first reply in 5.992 seconds. All 30 saves passed. A local disposable PostgreSQL server ran out of space and exited during the initial suite. After replacing that instance the unchanged sources passed the full suite including both databases, the new parent and child forms and the original blog URLs.

## Giving the next maintainer equal weight

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/b406afea7cf423aa3f97dd2d1ad2993c794491a5). The next three cover [PR 28](https://github.com/tramhq/tram/pull/28) on its proposed merge. The new app reached a saved browser reply in 9.359 seconds and 4.614 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49031111436/job/150815070939) | 529 / 547 | 524 / 545 | 578 / 593 | 558 / 567 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49031111396/job/150815070385) | — | — | 382 / 389 | 374 / 392 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49031541835/job/150816476934) | 570 / 586 | 565 / 595 | 634 / 640 | 600 / 656 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49031542016/job/150816477634) | — | — | 485 / 511 | 509 / 524 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49031542026/job/150816477843) | 1,311 / 1,335 | 1,342 / 1,440 | 1,404 / 1,450 | 1,388 / 1,415 |

The lifetime direction change updates documentation and templates only. The reference benchmark still runs on both revisions.

### Does compiling less of the blog help live edits?

Keep Go’s normal compiler settings. An initial WSL2 trial looked promising. Four more alternating blocks found no consistent controller gain. Disabling optimization and inlining for controller and view packages also displaced a caller’s matching compiler flag in a separate build probe.

Go 1.27.5, the blog at the [public path change](https://github.com/tramhq/tram/pull/27), warm builds. A used the normal development server. B used a disposable overlay that added `-gcflags=./app/controllers=-N -l` and `-gcflags=./app/views/...=-N -l` to its child builds. Each session timed five live controller and five live view edits. Check the changed heading in a real response and recover from a broken edit. All 20 sessions checked recovery. Measure from the start of the save, including the write. Entries are median / nearest-rank p95 / worst milliseconds. Counts over one second are individual failed saves.

| Order | Settings | Saves per kind | Controller | View | Over budget |
| --- | --- | --- | --- | --- | --- |
| Initial ABBA | A | 10 | 859.5 / 1,257 / 1,257 | 727.5 / 823 / 823 | 3 |
| Initial ABBA | B | 10 | 707.5 / 781 / 781 | 699 / 841 / 841 | 0 |
| ABBA BAAB ABBA BAAB | A | 40 | 709.5 / 1,146 / 3,763 | 685.5 / 788 / 3,584 | 4 |
| ABBA BAAB ABBA BAAB | B | 40 | 713.5 / 982 / 2,155 | 627 / 773 / 1,012 | 3 |

The initial controller misses took 1,257, 1,037 and 1,119 ms. The longer run’s controller misses were 3,763, 2,446 and 1,146 ms for A and 1,060 and 2,155 ms for B. Its view misses were 3,584 ms for A and 1,012 ms for B. The slow A view spent 2,469 ms writing and 1,086 ms building. The 3,763 ms controller save spent 3,720 ms building. The other nine writes rounded to zero milliseconds. Shared machine activity varied. These measurements cannot isolate the underlying cause. Vary the app’s actual Go packages and measure the steps again as it grows.

## Selecting a SQLite filename

A WSL2 new app reached a saved reply in 5.024 seconds. All 30 edits with the SQLite filename check passed. Each entry shows median / worst milliseconds across five edits.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| WSL2 blog | 621 / 646 | 657 / 678 | 694 / 746 | 656 / 664 |
| WSL2 new app | — | — | 494 / 501 | 478 / 498 |

## OpenWiki workflow review

The workflow runs on request and leaves the Go sources unchanged. On WSL2 the first attempt stopped before timing any edits because Go found an invalid Git directory above the temporary blog. Moving the temporary directory let the checks run. Each cell shows median / worst milliseconds over five edits.

| Base | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| b406afe | 867 / 1,217 | 734 / 775 | 639 / 1,182 | 650 / 709 |
| a0e3345, same Go sources | 711 / 926 | 635 / 660 | 728 / 749 | 775 / 829 |

The fifth controller edit spent 828 ms linking. The second live controller edit spent 1,154 ms building. Both missed the Linux limit. All edits passed on the repeat after a documentation merge. Both runs recovered from broken edits and a missing view.

## Inspecting migration history in a broken app

The first two rows cover [the preceding merge](https://github.com/tramhq/tram/commit/a0e3345cf0acab7eec2cfe1181f4061532d5d39e). The next three cover [PR 29](https://github.com/tramhq/tram/pull/29) on its proposed merge. The new app reached a saved browser reply in 12.846 seconds and 4.605 seconds respectively. Entries are median / worst milliseconds across five edits. The one-second limit applies to each Linux edit. Windows reports timings.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux on main](https://github.com/tramhq/tram/actions/runs/49032072176/job/150818172524) | 490 / 503 | 482 / 510 | 553 / 562 | 554 / 555 |
| [GitHub new app on main](https://github.com/tramhq/tram/actions/runs/49032072105/job/150818171891) | — | — | 586 / 618 | 579 / 609 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49032173728/job/150818501316) | 460 / 465 | 463 / 472 | 503 / 513 | 496 / 502 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49032173731/job/150818500936) | — | — | 512 / 523 | 476 / 506 |
| [GitHub Windows](https://github.com/tramhq/tram/actions/runs/49032173627/job/150818500507) | 1,450 / 1,509 | 1,489 / 1,520 | 1,599 / 1,610 | 1,531 / 1,584 |
| WSL2 blog before comparison check | 704 / 6,061 | 640 / 768 | 937 / 1,775 | 1,007 / 1,227 |
| WSL2 new app before comparison check | — | — | 532 / 624 | 510 / 550 |
| WSL2 blog unchanged repeat | 771 / 1,164 | 682 / 882 | 724 / 747 | 858 / 1,222 |
| WSL2 blog with comparison check | 673 / 1,112 | 639 / 839 | 739 / 1,087 | 671 / 722 |
| WSL2 new app with comparison check | — | — | 511 / 650 | 503 / 647 |
| WSL2 blog with comparison check, unchanged repeat | 660 / 813 | 670 / 832 | 702 / 744 | 731 / 787 |

The first WSL2 test of migration status preceded the restored history comparison check. The new app reached a saved reply in 16.615 seconds. On the blog the fifth direct controller edit took 6,061 ms. The interval from the first build action to link accounted for 5,641 ms. Live controller edits 3 and 5 took 1,380 and 1,775 ms, including 1,319 and 1,711 ms building. Live view edits 2, 3 and 4 took 1,007, 1,227 and 1,126 ms with builds of 976, 1,175 and 1,072 ms. On the unchanged repeat controller edit 3 took 1,164 ms including 617 ms linking. Live view edits 2 and 3 took 1,222 and 1,170 ms with builds of 1,194 and 1,139 ms. All nine slow saves failed the checks. The writes rounded to zero. System-wide I/O pressure was high during both runs. Other work shared this machine. Neither run isolates a cause.

A separate local suite ran from a plain archive with an empty `.git` directory above it. Go failed to obtain a revision at the first live Phase 3 build. Moving the unchanged archive to a directory outside that tree made the complete suite pass with normal build settings.

With the comparison check, the new app saved its first reply in 4.951 seconds. The fourth direct controller edit took 1,112 ms, including 739 ms linking. The third live controller edit took 1,087 ms, with 1,050 ms building. Both writes rounded to zero. Initial startup for this live run took 6,878 ms after the build, separate from the saves. The unchanged repeat passed all 20 blog edits.

### Linux checks after the platform decision

The [first proposal for PR 31](https://github.com/tramhq/tram/commit/431919574a7c85e0a9b15fe889e84663118f53f1) passed all four Linux jobs. The new app saved a reply in 13.02 seconds. The [former Windows job](https://github.com/tramhq/tram/actions/runs/49033333477/job/150822254045) failed `TestMigrationStatusSQLiteLink`. A directory link followed by `..` can identify a different database there. That failure stands. [PR 33](https://github.com/tramhq/tram/pull/33) retired native Windows support and testing. On Linux the test now requires a working link, checks that a second database stays untouched and refuses a database at the target’s WAL path.

The first two rows show the first proposal for PR 31. The next two show the proposed merge for PR 33, where a new app saved a reply in 11.337 seconds. Entries are median / worst milliseconds over five edits.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49033333466/job/150822254128) | 556 / 561 | 550 / 564 | 605 / 614 | 583 / 589 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49033333465/job/150822253629) | — | — | 558 / 566 | 570 / 597 |
| [GitHub Linux](https://github.com/tramhq/tram/actions/runs/49035655863/job/150829765847) | 465 / 469 | 463 / 469 | 504 / 512 | 479 / 503 |
| [GitHub new app](https://github.com/tramhq/tram/actions/runs/49035655839/job/150829765414) | — | — | 358 / 386 | 349 / 356 |
| WSL2 blog, discarded compatibility trial | 769 / 913 | 655 / 714 | 756 / 1,026 | 673 / 755 |
| WSL2 new app, same trial | — | — | 607 / 628 | 621 / 797 |

During a separate compatibility experiment on WSL2, the third live controller edit took 1,026 ms. The write and rename rounded to zero. That run failed the Linux budget. The new app saved a reply in 4.728 seconds. The compatibility code was discarded. These local samples describe that experiment only.

## Filtering saved posts by reply availability

On WSL2 with Go 1.27.5 and a warm cache, [the baseline](https://github.com/tramhq/tram/commit/2b5d24652bf743056e3a10cc72bf9c7c35de7a84) reached a saved reply from an empty directory in 3.435 seconds. With [the saved list filter](DECISIONS.md#d112-filter-saved-posts-before-paging) the same benchmark took 3.615 seconds. Each cell gives median / worst milliseconds across five saves. Each save must take less than one second.

| Run | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Baseline blog | 730 / 815 | 688 / 806 | 737 / 935 | 761 / 857 |
| Baseline new app | — | — | 615 / 912 | 578 / 661 |
| Filtered blog | 699 / 1,058 | 679 / 755 | 726 / 792 | 699 / 1,079 |
| New app with the same CLI | — | — | 465 / 491 | 460 / 537 |
| Filtered blog unchanged repeat | 627 / 642 | 717 / 800 | 704 / 809 | 627 / 653 |

Two edits failed. Direct controller save 1 spent 637 ms building outside the link action, including 574 ms from the first build action to link. Linking took 411 ms and restart through HTTP took 11 ms. Live view save 5 spent 1,036 ms in the build. Both writes rounded to zero. All 20 blog saves passed on the unchanged repeat. Both runs recovered after a broken edit and a missing view. These samples do not isolate a cause for the misses.

## Switching back with saved posts and pending replies

The [rollback exercise](DECISIONS.md#d113-keep-saves-and-pending-replies-across-a-rollback) changes test code only. With the same app and CLI as [e4e32d1](https://github.com/tramhq/tram/commit/e4e32d1b5e3f04776aa84ef5f453d8d6e96fc2d5), a separate warm run on WSL2 with Go 1.27.5 reached a saved browser reply in 3.420 seconds from an empty directory. All 30 saves passed on the first run. Each cell gives median / worst milliseconds over five saves.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 660 / 755 | 747 / 823 | 693 / 748 | 680 / 704 |
| New app | — | — | 498 / 766 | 484 / 509 |

## Testing two browsers in one app

With the [generated browser helper](DECISIONS.md#d114-keep-two-people-signed-in-to-one-test-app) on WSL2 and Go 1.27.5, all 30 warm saves passed on the first run. Each cell gives median / worst milliseconds across five saves. The empty-directory benchmark reached a saved browser reply in 2.874 seconds.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 569 / 577 | 578 / 606 | 608 / 611 | 595 / 603 |
| New app | — | — | 450 / 477 | 450 / 457 |

## Growing one generated app

On WSL2 with Go 1.27.5 and SQLite, a local probe at [b633984](https://github.com/tramhq/tram/commit/b633984cbe47cfff98dc23cacee2c5fb4e9bfedb) generated a fresh app at each size. Start with Post and add unrelated resources named Note01 through Note127 as needed. Give each `title:string body:text`. Keep scaffold setup and the initial build outside the timed saves. Use the same [live edit check](internal/check/watchloop.go) as the new-app benchmark. Save five different Post headings in the controller and five in the HTML view. Verify the new heading over HTTP on each save. Controller save 5 also repairs a deliberate compile error.

All times are milliseconds. The first two columns of measurements show median / worst across five saves. The budget is under 1,000 for **every** save. Warm `TestCreatePost` before adding `posts.reading_minutes`. Time `db:migrate` including regeneration, then `go test -count=1 -run '^TestCreatePost$' ./app/controllers` twice. Time unchanged generation separately. These last three columns measure different work from a live save.

| Resources | Controller | View | Migrate | Focused test after migration / unchanged | Generate unchanged |
| --- | --- | --- | --- | --- | --- |
| 1 | 437 / 445 | 430 / 446 | 417 | 639 / 458 | 4.8 |
| 8 | 472 / 476 | 452 / 464 | 450 | 734 / 458 | 10.4 |
| 32 | 587 / 592 | 525 / 531 | 475 | 1,157 / 500 | 31.1 |
| 64 | 757 / 766 | 622 / 625 | 517 | 1,715 / 595 | 54.0 |
| 128 | 1,050 / 1,050 | 817 / 831 | 649 | 2,854 / 795 | 103.7 |
| 64 unchanged repeat | 757 / 769 | 635 / 651 | 555 | 1,807 / 576 | 55.3 |
| 128 unchanged repeat | 1,046 / 1,057 | 824 / 831 | 643 | 2,912 / 775 | 105.3 |

The live edits together changed three files, including the generated view. After writing the migration, only the schema dump and generated Post model changed. Repeating generation left all contents intact. That says little about the build cost. In a separate trace, the focused test after migration compiled 7, 38 and 134 packages at 1, 32 and 128 resources. Every resource’s view package compiled again. The unchanged test still linked a binary.

### Where the 128-resource controller saves missed

All five saves missed on both ordinary runs and on the instrumented run. Each row gives all five durations in order. The first save used a rename. Writing and renaming rounded to zero.

| Run | Save to HTTP | Generation | Build |
| --- | --- | --- | --- |
| First | 1,035 / 1,050 / 1,050 / 1,047 / 1,050 | 99 / 104 / 102 / 100 / 101 | 897 / 892 / 897 / 897 / 913 |
| Unchanged repeat | 1,057 / 1,046 / 1,051 / 1,044 / 1,032 | 102 / 101 / 106 / 102 / 102 | 898 / 895 / 889 / 891 / 893 |
| Trace | 1,052 / 1,045 / 1,073 / 1,113 / 1,048 | 102 / 100 / 103 / — / 102 | 907 / 903 / 926 / — / 908 |

The first miss took 25 ms to reach generation, 99 to generate, 897 to build, 11 to start and 3 more to see the new page. In four usable traces, the median compiler durations were 250 ms for the controller package and 238 ms for the router. The median link took 285 ms. Clock drift of 1.478 ms invalidated the fourth trace breakdown. The dev server logged 103 ms generating and 965 ms building around that save. We could not reliably match them to the edit, so those cells are blank. The measured 1,113 ms to HTTP still counts. These are observations on synthetic apps, with 16 logical CPUs visible to Go. They establish no general limit on app size.

### Checking the handover

A separate run of the usual blog and empty-directory checks used the unchanged CLI and app from [5035437](https://github.com/tramhq/tram/commit/50354377010bfe2f41f1bcf73554911c0d5df77d) with Go 1.27.5 on WSL2 and a warm cache. All 30 saves passed on the first run. The empty-directory benchmark reached a saved browser reply in 2.792 seconds. Each cell gives median / worst milliseconds across five saves.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 562 / 576 | 575 / 588 | 607 / 628 | 598 / 610 |
| New app | — | — | 449 / 459 | 446 / 453 |

## Reusing view compilation and Go formatting

Run `go run ./internal/check growth` by itself with a warm Go build cache. The [check](internal/check/growth.go) repeats the [earlier exercise](#growing-one-generated-app) from this checkout. These WSL2 runs used Go 1.27.5, 16 logical CPUs and SQLite. The control used the same check on [5035437](https://github.com/tramhq/tram/commit/50354377010bfe2f41f1bcf73554911c0d5df77d). The last two runs used the same code with [reuse during development](DECISIONS.md#d115-reuse-unchanged-work-on-a-live-save). Each cell gives median / worst milliseconds for five saves to HTTP.

| Resources | Old controller | Controller | Controller repeat | Old view | View | View repeat |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 437 / 453 | 428 / 443 | 445 / 456 | 436 / 470 | 422 / 428 | 422 / 433 |
| 8 | 464 / 486 | 454 / 460 | 452 / 455 | 458 / 474 | 458 / 463 | 445 / 454 |
| 32 | 588 / 603 | 568 / 580 | 571 / 584 | 521 / 538 | 501 / 518 | 512 / 520 |
| 64 | 785 / 793 | 710 / 732 | 700 / 713 | 627 / 641 | 593 / 598 | 603 / 627 |
| 128 | 1,033 / 1,044 | 958 / 961 | 956 / 970 | 816 / 841 | 730 / 739 | 736 / 755 |

The control failed on all five controller saves at 128 resources. Here are all five misses in milliseconds. Write and swap rounded to zero. The check finished the view, migration and model checks and exited with failure.

| Save | To HTTP | Wait | Generate | Build | Start | See page |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 1,042 | 37 | 101 | 888 | 12 | 4 |
| 2 | 1,033 | 24 | 100 | 896 | 11 | 3 |
| 3 | 1,044 | 37 | 102 | 888 | 12 | 6 |
| 4 | 1,019 | 22 | 102 | 881 | 11 | 3 |
| 5 | 1,029 | 22 | 102 | 890 | 11 | 5 |

An intermediate version passed 50 saves with a worst time of 959 ms. It replaced the reusable results even on a failed pass. Keeping the last successful pass instead gave 100 passes in two runs. At 128 resources the controller saves took 961 / 958 / 956 / 958 / 952 ms, then 970 / 956 / 958 / 944 / 953 ms. That leaves only 30 ms at the slowest point on this fixture. These measurements predate the extra untimed request that checks both final headings together.

### After adding a field

Each time cell gives first run / second run with the final code in milliseconds. Within each run, the first test follows `db:migrate`. Rerun the same test with `-count=1` before timing an unchanged `generate`. Each app also saved and read back 4,294,967,303 minutes through the generated model to catch a 32-bit field.

| Resources | Migrate | First test | Same test again | Generate unchanged |
| --- | --- | --- | --- | --- |
| 1 | 421 / 418 | 641 / 641 | 450 / 447 | 4 / 5 |
| 8 | 436 / 440 | 739 / 737 | 464 / 471 | 11 / 10 |
| 32 | 475 / 477 | 1,141 / 1,150 | 499 / 501 | 31 / 32 |
| 64 | 530 / 519 | 1,762 / 1,693 | 610 / 578 | 59 / 56 |
| 128 | 642 / 651 | 2,886 / 2,865 | 772 / 763 | 104 / 105 |

At 128 resources the live edits changed three of 1,427 files. After writing the migration, two of 1,428 changed, the schema dump and the Post model. Unchanged generation left every file’s contents intact. This check cannot see a rewrite of identical bytes. The first test after migration still takes nearly three seconds. The one-second limit applies to each warm save to HTTP.

### Checking both headings together

The final [live check](internal/check/watchloop.go) makes one more untimed request. A simulated server lost the controller edit during the view rebuild and passed every single-heading check. It failed when one response had to contain both final edits.

On the same WSL2 setup, the first run **failed**. The fifth controller save at 128 resources took 1,013 ms. The unchanged repeat passed all 50 saves. Each cell shows median / worst milliseconds for five saves.

| Resources | Controller | View | Controller repeat | View repeat |
| --- | --- | --- | --- | --- |
| 1 | 436 / 455 | 428 / 435 | 427 / 451 | 427 / 454 |
| 8 | 459 / 481 | 444 / 458 | 468 / 473 | 450 / 451 |
| 32 | 577 / 581 | 513 / 519 | 568 / 577 | 511 / 515 |
| 64 | 711 / 715 | 584 / 603 | 695 / 706 | 602 / 644 |
| 128 | 973 / 1,013 | 745 / 811 | 952 / 971 | 733 / 740 |

The five controller saves at 128 took 974 / 973 / 952 / 948 / 1,013 ms. On the last save, repairing the broken build took 27 ms to reach generation, 17 ms to generate, 951 ms to build, 11 ms to start and 6 ms to see the new page. Write and swap rounded to zero. The four earlier builds took 911 / 908 / 894 / 893 ms. The longer build accounts for the miss. Its cause is unknown. The repeat took 971 / 944 / 964 / 948 / 952 ms. The first test after migration took 2,878 ms and then 769 ms on unchanged code. In the second run those tests took 2,873 and 768 ms.

All 30 regular saves passed on the first run. The empty-directory benchmark reached a saved browser reply in 2.823 seconds. Each cell gives median / worst milliseconds across five edits.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 570 / 571 | 572 / 611 | 592 / 601 | 604 / 612 |
| New app | — | — | 468 / 492 | 441 / 459 |

## Compiling the generated router

**Build comparison.** [A 1,013 ms save](#checking-both-headings-together) spent 951 ms in `go build`. Try the same controller edit on a disposable app with 128 scaffolded resources plus the starter Pages route. Compare four ways of registering those routes. Keep the same actions, root redirect and route order. Use Go 1.27.5 on WSL2 with 16 logical CPUs. Warm each version. For each build give the Posts heading a unique value. Build to a new filename with `CGO_ENABLED=0 go build -ldflags="-s -w" -o "$binary" .`.

Each series tried all six orders of three versions, one build per version in each order. Times cover the Go command alone, in milliseconds. Run three additional builds of each version with an action graph to see the compiler and linker separately. The last three columns show the medians of those separate traces.

| Series | Registration | Build median (range) | Controllers | Router | Link |
| --- | --- | --- | --- | --- | --- |
| 1 | One function | 925 (921–958) | 242 | 233 | 282 |
| 1 | Function per resource | 846 (841–860) | 241 | 151 | 277 |
| 1 | Per resource with shared adapters | 865 (856–869) | 242 | 174 | 281 |
| 2 | One function | 932 (922–944) | 243 | 234 | 281 |
| 2 | Function per resource | 846 (837–874) | 245 | 153 | 281 |
| 2 | Per resource inside controllers | 837 (830–845) | 366 | 24 | 297 |

The first change added 11,658 bytes of generated Go and 28,672 bytes to the stripped binary on this fixture. Sharing adapters for IDs and forms saved some source but cost time in the router. Moving all the wiring into the controllers package left a forwarding call in the router and carried much of that cost into the controllers. See [D116](DECISIONS.md#d116-register-each-resource-in-its-own-function) for the choice. These numbers exclude the watcher, generation, starting the app and seeing the changed response.

### Live saves after splitting the router

Use the same [growth check](REFERENCE.md#time-the-same-edit-as-an-app-grows) on WSL2. Each cell gives median / worst milliseconds across five warm saves to the changed page at the same address. The [earlier 1,013 ms repair](#checking-both-headings-together) prompted this comparison. All 100 saves passed in two runs. At 128 resources the controller saves took 872 / 880 / 912 / 887 / 868 ms, then 890 / 906 / 884 / 871 / 866 ms. The last save in each group repaired the failed build. Each page kept both edits.

| Resources | Controller | View | Controller repeat | View repeat |
| --- | --- | --- | --- | --- |
| 1 | 446 / 454 | 422 / 433 | 436 / 444 | 427 / 432 |
| 8 | 459 / 471 | 450 / 465 | 456 / 476 | 456 / 462 |
| 32 | 540 / 548 | 508 / 523 | 549 / 556 | 505 / 508 |
| 64 | 674 / 707 | 598 / 601 | 672 / 675 | 581 / 611 |
| 128 | 880 / 912 | 733 / 741 | 884 / 906 | 734 / 740 |

The larger fixture showed a clearer difference than the smaller ones. The two earlier medians at 128 were 973 and 952 ms. At one resource they were 436 and 427 ms. These are local comparisons. There is no guarantee for every app of a given size.

The schema change still affected two of 1,428 files at 128 resources. Migration took 646 ms, the first test took 2,788 ms, and the same test again took 776 ms. Running the exercise a second time gave 655, 2,890 and 764 ms. Unchanged generation took 108 and 107 ms. The new layout still compiles the whole router package.

All 30 regular saves passed on the first run. The empty-directory benchmark reached a saved browser reply in 2.806 seconds. Each cell gives median / worst milliseconds across five edits.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 571 / 584 | 581 / 594 | 613 / 633 | 599 / 612 |
| New app | — | — | 452 / 464 | 442 / 448 |

## Replying during a mail delay

Run `go run ./internal/check devloop viewloop watchloop` and then `go run ./internal/check benchmark` separately with the matching CLI. These WSL2 runs used Go 1.27.5, SQLite and a warm build cache. All 30 saves passed on the first run. The empty-directory benchmark reached a saved browser reply in 2.768 seconds. Each cell gives median / worst milliseconds for five saves. The [blocked delivery check](DECISIONS.md#d117-keep-replies-and-ready-mail-moving) ran separately.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 573 / 581 | 581 / 590 | 595 / 614 | 600 / 620 |
| New app | — | — | 441 / 466 | 445 / 458 |

## Following a guest chapter link

Run `go run ./internal/check devloop viewloop watchloop` and then `go run ./internal/check benchmark` separately with the matching CLI. These WSL2 runs used Go 1.27.5, SQLite and a warm build cache. All 30 saves passed on the first run. The empty-directory benchmark reached a saved browser reply in 2.802 seconds. Each cell gives median / worst milliseconds for five saves. The [chapter replay](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff) ran separately.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 574 / 587 | 585 / 601 | 597 / 605 | 583 / 600 |
| New app | — | — | 446 / 459 | 451 / 454 |

## Adding a column to an installed app

The [column generator](DECISIONS.md#d119-add-a-column-after-the-migrations-the-app-registered) builds the migration package only when requested. The regular warm saves on WSL2 used Go 1.27.5 and SQLite. Run `go run ./internal/check devloop viewloop watchloop`, then `go run ./internal/check benchmark` separately with the matching CLI. Each cell shows the median / worst milliseconds over five edits.

| Run | App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- | --- |
| First | Blog | 578 / 590 | 592 / 599 | 599 / 608 | 598 / 610 |
| First | New app | — | — | 456 / 474 | 448 / 455 |
| Isolated repeat | Blog | 580 / 591 | 587 / 594 | 615 / 618 | 603 / 612 |
| Isolated repeat | New app | — | — | 452 / 465 | 450 / 458 |

All 60 saves passed. The first run overlapped setup of a local database service. The unchanged repeat ran alone. From an empty directory to a saved browser reply took 3.190 seconds, then 2.988 seconds. These times exclude installing the CLI.

### Checking attachment deletion on PostgreSQL 18

The [attachment test](blog/db/setup/attachments_test.go) accepts the [new error for a restricted delete](https://www.postgresql.org/docs/18/release-18.html) as well as the previous one. The same WSL2 commands and setup as above passed all 30 edits on the first run. Median / worst milliseconds over five saves each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 589 / 606 | 591 / 605 | 603 / 611 | 600 / 624 |
| New app | — | — | 446 / 471 | 450 / 453 |

From an empty directory to a saved browser reply took 3.016 seconds with the matching CLI already installed.

## Scaffolding a booking window

The [filename check](DECISIONS.md#d120-keep-scaffold-files-in-the-go-build) runs when creating a scaffold. The regular edit checks below use the blog and the standard Post and Comment scaffolds. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 599 / 602 | 592 / 606 | 602 / 623 | 604 / 610 |
| New app | — | — | 445 / 451 | 451 / 456 |

From an empty directory to a saved browser reply took 2.926 seconds with the matching CLI already installed.

## Adding native checkboxes to a new app

The [installed journal check](internal/check/consumer_history.go) tries a checkbox and a radio button in the starter’s layout. This runs separately from the empty-directory benchmark. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 586 / 587 | 589 / 635 | 606 / 609 | 605 / 626 |
| New app | — | — | 445 / 466 | 451 / 475 |

From an empty directory to a saved browser reply took 2.922 seconds with the matching CLI already installed.

## Keeping reply IDs after a delete

The blog now upgrades an existing table before testing replies. Both databases also passed the separate [restart under load](REFERENCE.md#keep-replying-while-mail-is-stuck). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 576 / 597 | 590 / 596 | 656 / 700 | 607 / 637 |
| New app | — | — | 445 / 460 | 460 / 497 |

From an empty directory to a saved browser reply took 2.9 seconds with the matching CLI already installed.

## Paging a live discussion

[Keep the latest 25 replies live](DECISIONS.md#d122-keep-a-long-discussion-readable). Both databases also passed the separate [restart with a blocked delivery](REFERENCE.md#keep-replying-while-mail-is-stuck). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 607 / 684 | 595 / 646 | 587 / 599 | 590 / 597 |
| New app | — | — | 449 / 478 | 437 / 446 |

From an empty directory to a saved browser reply took 2.819 seconds with the matching CLI already installed.

## Testing a job without building the pages

[Run jobs, models and mailers with a broken controller](DECISIONS.md#d123-test-a-job-while-a-page-is-broken). Measure ordinary edits in the working app. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 571 / 579 | 583 / 605 | 616 / 673 | 596 / 614 |
| New app | — | — | 471 / 516 | 457 / 482 |

From an empty directory to a saved browser reply took 2.937 seconds with the matching CLI already installed.

## Finishing an editor digest without scheduling another

[Drain a schedule](REFERENCE.md#retire-the-daily-digest) and check queued replies through a restart on both databases. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 568 / 595 | 579 / 591 | 606 / 609 | 596 / 600 |
| New app | — | — | 446 / 453 | 446 / 447 |

From an empty directory to a saved browser reply took 3.002 seconds with the matching CLI already installed.

## Leaving jobs for another app version

[Exercise a queue with 50,000 older runs](REFERENCE.md#upgrade-a-worker-with-pending-jobs). Test the worker and the migration on both databases. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 565 / 576 | 574 / 582 | 593 / 618 | 587 / 610 |
| New app | — | — | 429 / 446 | 435 / 441 |

From an empty directory to a saved browser reply took 2.813 seconds with the matching CLI already installed.

## Checking a long migration history

[Try 1,000 recorded versions](DECISIONS.md#d126-use-the-checked-migration-history) separately from a fresh install. Verify both immediate and deferred attempts to change the history. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 580 / 590 | 580 / 621 | 599 / 607 | 595 / 608 |
| New app | — | — | 446 / 453 | 429 / 443 |

From an empty directory to a saved browser reply took 2.852 seconds with the matching CLI already installed.

## Polling schedules as the app grows

The [scheduler](DECISIONS.md#d127-keep-unrelated-schedules-moving) now reads due names together. These timings cover the unchanged app’s edits. The separate schedule check exercises 128 registrations. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 573 / 578 | 581 / 608 | 594 / 640 | 600 / 618 |
| New app | — | — | 434 / 445 | 448 / 480 |

From an empty directory to a saved browser reply took 2.945 seconds with the matching CLI already installed.

## Opening the first page during startup

The [live check](DECISIONS.md#d128-open-the-first-page-when-the-address-appears) now requires the first request to succeed without retries. Waiting for the initial build is separate from timing each subsequent edit. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 601 / 639 | 588 / 609 | 593 / 614 | 593 / 619 |
| New app | — | — | 448 / 466 | 440 / 446 |

From an empty directory to a saved browser reply took 2.833 seconds with the matching CLI already installed.

## Keeping a reply through maintenance

[Maintenance mode](DECISIONS.md#d129-keep-an-unsent-reply-during-maintenance) adds two views to the blog. The first full check caught both names missing from the regeneration list. All 13 exercises passed after adding them. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 578 / 621 | 571 / 581 | 602 / 610 | 593 / 618 |
| New app | — | — | 440 / 452 | 446 / 451 |

From an empty directory to a saved browser reply took 2.805 seconds with the matching CLI already installed.

## Scaffolding after registered migrations

[Inspecting migration registrations](DECISIONS.md#d130-keep-a-fresh-install-in-step-with-an-upgrade) adds work to scaffolding. After rotating the disposable build cache, install the matching CLI and build both modules before measuring. The benchmark was the first run of the app tests in this batch. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 577 / 579 | 573 / 595 | 606 / 617 | 599 / 606 |
| New app | — | — | 429 / 443 | 428 / 469 |

From an empty directory to a saved browser reply took 6.841 seconds with the matching CLI already installed.

## Saving during a build

On [main after the migration change](https://github.com/tramhq/tram/commit/ccadb26ca5726b7fedc05f6f9f48012a5378c72e), the [first reference job](https://github.com/tramhq/tram/actions/runs/49151438188/job/151199006018) stopped in the SQLite checks. `TestWatch` reported “controller edit served a stale view” at `internal/dev/dev_test.go:195` after 3.59 s. Later steps did not run. The failure concerned page contents. The [unchanged repeat](https://github.com/tramhq/tram/actions/runs/49151438188/job/151200965724) passed. The four blog edit sets recorded median / worst times of 662 / 685, 607 / 625, 707 / 737 and 669 / 694 ms. See [the overlap check](DECISIONS.md#keep-overlapping-saves-out-of-a-running-app). The failed job did not record the order of individual file reads.

On WSL2 with Go 1.27.5 and SQLite, run `go run ./internal/check growth` on its own. The first prototype rewrote every file in the build overlay on every save. All 50 saves passed. The slowest view edit at 128 resources took 950 ms. A separate profile put writing the copies with corrected view paths at 47–49 ms. Reusing unchanged files brought preparation to about 1.2 ms on a warm pass. Reading the inputs after compilation took another 9 ms.

Each save column shows median / worst milliseconds over five changes to that heading. The final two columns give the first focused test after adding a column and its unchanged repeat on the revised watcher, in milliseconds. All 50 saves on the revised watcher passed on the first run.

| Resources | Prototype controller | Prototype view | Controller | View | After migration | Unchanged repeat |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 429 / 445 | 469 / 475 | 429 / 445 | 427 / 445 | 652 | 467 |
| 8 | 457 / 485 | 494 / 503 | 457 / 469 | 451 / 452 | 741 | 476 |
| 32 | 553 / 562 | 578 / 583 | 549 / 559 | 502 / 508 | 1,109 | 509 |
| 64 | 699 / 726 | 717 / 732 | 657 / 673 | 588 / 615 | 1,628 | 588 |
| 128 | 920 / 927 | 942 / 950 | 886 / 893 | 741 / 748 | 2,762 | 766 |

An intermediate version reusing private files at 128 resources measured 876 / 909 ms for the controller and 755 / 763 ms for the view. That run preceded the final check of generation inputs. Every size in both full runs read back 4,294,967,303 after the migration.

## Serving a settled edit

[Watch existing files through a second edit](DECISIONS.md#keep-overlapping-saves-out-of-a-running-app). The live tests include the time to prepare Go’s build overlay. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 583 / 587 | 572 / 601 | 608 / 615 | 599 / 605 |
| New app | — | — | 444 / 453 | 429 / 452 |

From an empty directory to a saved browser reply took 3.666 seconds with the matching CLI already installed.

## Growing with merged fields

[Keep field meanings across branches](DECISIONS.md#d131-keep-field-meanings-across-branches). These figures and the next table come from the first field-order trial before the [watcher change](#saving-during-a-build). Run `go run ./internal/check growth` alone on SQLite. In one WSL2 run with Go 1.27.5 all 50 warm saves passed at the first attempt. For each heading, five saves give median / worst milliseconds to the new HTTP response. Controller saves include repairing a broken edit. Setup in seconds runs from each size announcement to the start of its first timed save. The last two columns time the same focused test in milliseconds.

| Resources | Setup (s) | Controller | View | After migration | Unchanged repeat |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 1.49 | 424 / 426 | 428 / 445 | 638 | 467 |
| 8 | 4.49 | 463 / 483 | 447 / 457 | 743 | 480 |
| 32 | 15.21 | 532 / 544 | 500 / 514 | 1,108 | 512 |
| 64 | 30.27 | 657 / 666 | 574 / 580 | 1,635 | 575 |
| 128 | 63.37 | 859 / 873 | 729 / 730 | 2,758 | 765 |

At 128 resources [scaffolding](DECISIONS.md#d130-keep-a-fresh-install-in-step-with-an-upgrade) runs the migration inspector once per resource. The five setups together took 114.83 of 165.58 seconds. The last schema change affected two of 1,428 files. Migration including generation took 649 ms, unchanged generation 109 ms. Every size read back 4,294,967,303.

## Upgrading generated models

[Name the fields and pair the query helpers](REFERENCE.md#upgrade-generated-models) in a blog with the new generated model order. The larger app exercise is [above](#growing-with-merged-fields). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 581 / 627 | 575 / 587 | 600 / 611 | 593 / 606 |
| New app | — | — | 441 / 451 | 435 / 464 |

From an empty directory to a saved browser reply took 3.623 seconds with the matching CLI already installed.

## Growing with a versioned dump

Repeat [the same growth check](#growing-with-merged-fields) after the [watcher change](#saving-during-a-build) and [marking the generated dump](DECISIONS.md#stop-an-older-tool-before-it-rewrites-a-model). On WSL2 with Go 1.27.5 and SQLite all 50 warm saves passed at the first attempt. The setup column measures seconds to the start of the first timed save at each size. Save columns give median / worst milliseconds over five edits. Time the first focused test after migration and its unchanged repeat separately in milliseconds. Each size saved and read back 4,294,967,303.

| Resources | Setup (s) | Controller | View | After migration | Unchanged repeat |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 1.49 | 423 / 444 | 426 / 428 | 643 | 491 |
| 8 | 4.52 | 452 / 464 | 445 / 456 | 737 | 464 |
| 32 | 15.25 | 555 / 555 | 503 / 517 | 1,121 | 494 |
| 64 | 30.43 | 652 / 653 | 588 / 620 | 1,614 | 572 |
| 128 | 63.52 | 880 / 893 | 745 / 749 | 2,783 | 765 |

## Saving after the generator upgrade

The [upgrade trial](DECISIONS.md#stop-an-older-tool-before-it-rewrites-a-model) tested mixed versions separately. These timings use matching tools throughout. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 574 / 591 | 577 / 587 | 615 / 625 | 593 / 597 |
| New app | — | — | 431 / 447 | 427 / 455 |

From an empty directory to a saved browser reply took 3.560 seconds with the matching CLI already installed.

## Two workers claiming mail

[Allow a second worker to take other ready mail](DECISIONS.md#d132-keep-a-second-mail-worker-busy). The [restart trial](REFERENCE.md#keep-replying-while-mail-is-stuck) ran separately. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 584 / 595 | 571 / 585 | 615 / 622 | 586 / 613 |
| New app | — | — | 445 / 456 | 432 / 444 |

From an empty directory to a saved browser reply took 3.762 seconds with the matching CLI already installed.

## Keeping replies out of the post history

[Read the post under a lock](DECISIONS.md#d133-keep-guest-replies-out-of-the-post-history). Run the [single-connection restart trial](REFERENCE.md#keep-replying-while-mail-is-stuck) separately. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 573 / 590 | 570 / 580 | 600 / 631 | 595 / 600 |
| New app | — | — | 439 / 452 | 445 / 448 |

From an empty directory to a saved browser reply took 3.703 seconds with the matching CLI already installed.

## Testing the monthly export

[Keep the archive and jobs independently testable](DECISIONS.md#d134-test-the-monthly-export-in-isolation). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 530 / 532 | 588 / 598 | 564 / 579 | 585 / 593 |
| New app | — | — | 447 / 455 | 445 / 453 |

From an empty directory to a saved browser reply took 3.660 seconds with the matching CLI already installed.

## Keeping a saved address with one record

[Generate tables that reserve deleted IDs](DECISIONS.md#d135-keep-a-saved-address-with-one-record). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 525 / 538 | 575 / 579 | 555 / 564 | 586 / 601 |
| New app | — | — | 440 / 447 | 440 / 445 |

From an empty directory to a saved browser reply took 3.706 seconds with the matching CLI already installed.

## Upgrading a table with replies and files

[Keep an old post URL from accepting a new reply](DECISIONS.md#d136-upgrade-a-parent-with-replies-and-files). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 532 / 551 | 567 / 578 | 549 / 567 | 581 / 594 |
| New app | — | — | 442 / 458 | 433 / 445 |

From an empty directory to a saved browser reply took 3.585 seconds with the matching CLI already installed.

## Opening a busy monthly archive

[Page the website and export the whole month](DECISIONS.md#d137-page-the-website-and-export-the-whole-month). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 552 / 558 | 607 / 617 | 575 / 580 | 622 / 632 |
| New app | — | — | 452 / 470 | 488 / 516 |

From an empty directory to a saved browser reply took 3.944 seconds with the matching CLI already installed.

**[Handover rehearsal](AGENTS.md#how-i-run-tram).** With only the working instructions changed, the same checks passed on the first run. Median / worst milliseconds in the same order were 551 / 566, 612 / 665, 585 / 590, 613 / 623 for the blog and 459 / 478 and 452 / 456 for a new app. From an empty directory to a saved browser reply took 3.823 seconds.

## Finding a customer's latest order

[Index new nested scaffolds by parent and position](DECISIONS.md#d138-index-the-orders-belonging-to-one-customer). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 552 / 558 | 597 / 608 | 574 / 579 | 618 / 640 |
| New app | — | — | 450 / 465 | 457 / 465 |

From an empty directory to a saved browser reply took 3.838 seconds with the matching CLI already installed.

## Finish a validation response in development

[On the first run of PR 67](https://github.com/tramhq/tram/actions/runs/49173275148/job/151268818367), the race detector passed. In Phase 3, Chrome submitted a blank reply through `tram dev` with SQLite and the database cache. HTTP 422 arrived. The proxy reported a closed connection while copying the body. [The browser diagnostic](DECISIONS.md#d103-diagnose-an-action-without-logging-its-inputs) reported an incomplete chunked response after 9 ms without cancellation. The original form remained after five seconds. [The same job passed on the unchanged merge](https://github.com/tramhq/tram/actions/runs/49173275148/job/151270948445).

Reproduce the ordering with `go test -count=1 ./internal/dev -run '^TestChildProxyCompletesValidationResponse$'`. Let the app receive the full eight bytes. Hold the transport’s read for extra bytes until the client receives the headers. In Go 1.27.5 the HTTP server can close the request body on flushing the response. Reading it again can cause the transport to close the app connection before it finishes copying the page.

In a separate Chrome trial, all 12 ordinary blank replies passed on the old proxy. Pausing the extra read and delaying the response copy by 6 ms reproduced the reported failure. The proxy received 3,917 of 4,140 bytes. With [the change](internal/dev/child.go), all 4,140 arrived, Chrome replaced the form and the POST finished in 9 ms. This reproduces a cause consistent with the hosted failure. The original scheduling is unknown.

## Timing a validation response fix

[Check the whole validation page](#finish-a-validation-response-in-development). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 539 / 566 | 590 / 624 | 588 / 595 | 616 / 702 |
| New app | — | — | 448 / 504 | 443 / 481 |

From an empty directory to a saved browser reply took 3.722 seconds with the matching CLI already installed.

## Timing a reply behind a burst

[Measure the guest visit and delivery separately](DECISIONS.md#d139-measure-a-reply-and-its-mail-separately). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 526 / 554 | 591 / 597 | 571 / 585 | 596 / 619 |
| New app | — | — | 458 / 472 | 453 / 493 |

From an empty directory to a saved browser reply took 3.747 seconds with the matching CLI already installed.

**Before adding a second copy.** The [one-worker burst](REFERENCE.md#time-one-reply-behind-a-burst) verified 102 messages and 306 guest requests on each database. From release to Quiet’s message the receiver measured 2.711 s on SQLite and 2.353 s on PostgreSQL 18.7. Both missed the experimental 1.5 s target. The queues emptied in 2.715 and 2.355 s respectively. Each guest request took less than 500 ms.

On the same WSL2 setup, all 30 SQLite edits passed on the first run. The first browser reply took 3.989 s with the CLI installed. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 539 / 568 | 609 / 612 | 572 / 586 | 698 / 782 |
| New app | — | — | 451 / 461 | 458 / 474 |

**One slow controller repair.** On [the first main run](https://github.com/tramhq/tram/actions/runs/49213652392/job/151398947922) after #92, the new app saved its first reply in 4.339 s. The first four controller edits took 424–428 ms. The fifth, repairing the deliberate compile error, failed at 5.556 s. The build accounted for 5.531 s. No action graph was recorded. The slowest view edit took 488 ms. On the [unchanged repeat](https://github.com/tramhq/tram/actions/runs/49213652392/job/151399683730) the first reply took 5.025 s, the repair took 410 ms and the slowest edit took 444 ms. The original build delay remains unexplained.

## Checking an interrupted title correction

[Pause one editor while the other writes](DECISIONS.md#d140-keep-the-revision-that-supplied-the-old-title). Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 535 / 537 | 599 / 604 | 559 / 582 | 601 / 613 |
| New app | — | — | 442 / 453 | 446 / 451 |

From an empty directory to a saved browser reply took 3.682 seconds with the matching CLI already installed.

## Reading a complete response in a test

The [archive test](DECISIONS.md#d141-read-a-whole-page-in-a-controller-test) checks the whole page with the existing status requirement. The cache was rotated after the browser and installation checks. The blog and CLI were warmed before measuring. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 694 / 744 | 628 / 637 | 716 / 905 | 683 / 854 |
| New app | — | — | 450 / 455 | 447 / 463 |

From an empty directory to a saved browser reply took 7.316 seconds with the matching CLI already installed.

## Editing related resources

Run [`go run ./internal/check related`](REFERENCE.md#edit-a-post-with-three-child-collections) alone. On WSL2, Go 1.27.5, SQLite, the first run failed in 3 minutes 30 seconds with **20 of 60 saves** at or above one second. All four broken builds recovered. Both checks of changed files per app, all HTTP checks and 228 scaffold creation tests passed. The first two edits change headings on the posts index. The third changes the comment form on a post with a review and a bookmark.

| Resources | Controller | Index | Comment button | Focused bookmark test before / after / unchanged |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 451 / 486 | 459 / 508 | 491 / 532 | 772 / 602 / 521 |
| 32 | 601 / 607 | 571 / 586 | 1,208 / 1,702 | 1,344 / 1,078 / 684 |
| 64 | 744 / 768 | 628 / 646 | 1,054 / 1,074 | 1,578 / 1,136 / 634 |
| 128 | 1,142 / 1,313 | 823 / 861 | 1,717 / 1,938 | 2,741 / 1,976 / 845 |

Times in milliseconds. Each save column shows median / worst of five. The focused test column shows individual `go test -count=1` commands with the same sources for the last two. It switches from the same parent to another at 32 resources. These times include compiling and linking a test binary. They have no save threshold.

All five button edits missed at 32 (1,208, 1,702, 1,383, 1,107, 1,043), 64 (1,074, 1,054, 1,053, 1,054, 1,051) and 128 (1,760, 1,701, 1,657, 1,717, 1,938). All five controller saves missed at 128 (1,167, 1,313, 1,142, 1,098, 1,078). At 32 the builds alone took 988–1,663 ms and generation took 6–9 ms for those button edits. An earlier single 32-resource button edit took 763 ms. A single run cannot establish a cutoff for the number of resources.

**How we found it.** On [the earlier generator](https://github.com/tramhq/tram/commit/083a0e19392c7eada5fb5ff91a92237178c2d0ac), 128 unrelated resources passed ten heading saves, worst 906 ms. With three children per parent, the 128-resource controller took 1,100, 1,105, 1,084, 1,151 and 1,149 ms. The index passed. Tracing the same edits separately gave 1,127, 1,127, 1,104, 1,123 and 1,135 ms. Go spent 283–300 ms compiling controllers, 321–331 ms compiling the router and 294–308 ms linking. The unrelated router took 154–159 ms.

One comment button edit at 64 took 1,040 ms and at 128 took 1,671 ms. On each app, warm the test for the second group with `go test -x -count=1 -run '^TestCreateBookmark01$' ./app/controllers`. Edit the button, regenerate and run the same command twice. Look for compiler invocations under `app/views`. The first command after the edit compiled 65 and 129 view packages respectively. The unchanged repeat compiled none. At 128 the two test commands took 1,890 and 838 ms.

## Keeping the reference saves visible

The [related resources exercise](#editing-related-resources) and the blog share the save timer. It now reports every late save, even if a later request fails. The standard checks below are separate from the 20 misses above. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 566 / 588 | 613 / 623 | 558 / 614 | 603 / 650 |
| New app | — | — | 457 / 466 | 448 / 482 |

From an empty directory to a saved browser reply took 3.799 seconds with the matching CLI already installed.

## Saving with controller aliases

Repeat [`go run ./internal/check related`](REFERENCE.md#edit-a-post-with-three-child-collections) alone on WSL2 with Go 1.27.5 and SQLite. [Keep the actions where they were](DECISIONS.md#d142-keep-the-router-when-only-a-controller-body-changes). The controller saves at 128 resources took 881, 900, 865, 846 and 845 ms, down from [1,078–1,313 ms](#editing-related-resources). All controller and index saves passed at every size, including repairs. The check still exited 1 for **10 of 60 saves**. All 228 creation tests passed.

| Resources | Controller | Index | Comment button | Focused bookmark test before / after / unchanged |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 460 / 470 | 472 / 479 | 516 / 524 | 788 / 567 / 486 |
| 32 | 544 / 554 | 576 / 591 | 776 / 779 | 1,079 / 839 / 548 |
| 64 | 665 / 675 | 652 / 664 | 1,109 / 1,154 | 1,641 / 1,175 / 642 |
| 128 | 865 / 900 | 829 / 844 | 1,936 / 1,961 | 2,840 / 2,140 / 906 |

Median / worst save times in milliseconds. The last column shows individual test commands. All five comment edits missed at 64 (1,124, 1,154, 1,109, 1,078, 1,097) and at 128 (1,762, 1,961, 1,944, 1,936, 1,802). The 32-resource run passed this time. The dependency of every group on the same partials package remained.

### Which part of a controller edit costs a second?

Start with the [128 related resources](#editing-related-resources) and Go 1.27.5 on WSL2. These comparisons used [the earlier generator](https://github.com/tramhq/tram/commit/083a0e19392c7eada5fb5ff91a92237178c2d0ac) and disposable layouts. Keep the same requests and change the heading on each save. The fifth repairs a broken controller.

| Where the editable controllers lived | Five live edits in milliseconds | Separate traced run |
| --- | --- | --- |
| Original, before moving files | 1096, 1079, 1142, 1087, 1110 | 1105, 1105, 1081, 1107, 1084 |
| One group of four moved, router calls it directly | 820–843 | 831–856 |
| Four packages of 32, direct calls | 890–923 | 894–910 |
| Original, before trying Go aliases | 1103, 1133, 1111, 1177, 1157 | 1122, 1106, 1110, 1104, 1121 |
| One group moved, aliases in the original package | 797–826 | 825–864 |
| Same layout, edit outside the moved group | 1106, 1086, 1096, 1140, 1074 | 1114, 1109, 1118, 1134, 1082 |
| Four packages of 32, aliases, two different groups | 641–706 and 637–660 | 636–670 and 633–652 |

The last layout was fast, but adding another child to a moved parent failed. A test aimed at just `./app/controllers` can miss tests that moved. See [the choice](DECISIONS.md#d142-keep-the-router-when-only-a-controller-body-changes).

**Leave all editable files in place.** Build with `go build -ldflags='-s -w' -o "$out" .`, choosing a fresh output path and changing the heading each time. A separate package with exact method signatures could cut a median build from 1,094 to 827 ms but rejected a valid variadic action. Repeat with type aliases for the router’s inputs, alternating the order of both versions. At 128 related resources, six stripped builds fell from a median of 1,074 ms (1,047–1,120) to 828 ms (794–855). At 128 unrelated resources, the median fell from 889 to 763 ms. These figures exclude generation, restart and HTTP.

Three additional traces with `-debug-actiongraph` per layout showed the related router compiling for 307–320 ms before the change. With aliases, Go spent 41–43 ms compiling the aliases and reused the router. The alias content ID stayed the same across those edits. Two traced builds of the unrelated app exceeded a second, one before (1,251 ms, controllers 434 ms) and one after (1,016 ms, linker 441 ms). The prototype added 4,096 bytes to the related binary and 16,384 bytes to the unrelated one. Go can make different decisions for other changes and versions.

## Checking the generated controller types

The reference blog gained 21 generated aliases. The installed journal built with three, then four after another scaffold, then eleven after adding accounts on both databases. Both local versions used the same generator. The [rollback trial](DECISIONS.md#d142-keep-the-router-when-only-a-controller-body-changes) used two distinct tools. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 540 / 574 | 603 / 620 | 564 / 583 | 624 / 627 |
| New app | — | — | 449 / 488 | 450 / 462 |

From an empty directory to a saved browser reply took 3.812 seconds with the matching CLI already installed.

## Growing with controller aliases

Run `go run ./internal/check growth` separately on the same WSL2 setup with SQLite and Go 1.27.5. All 50 saves passed on the first run. At each size the last good page stayed up after a broken controller edit, then the repair reached the browser. Adding the reading column changed two generated files and the test read back 4,294,967,303. Generating again changed none.

| Unrelated resources | Controller | Index | Migration and generation | First post test / unchanged repeat |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 453 / 459 | 453 / 457 | 437 | 707 / 500 |
| 8 | 473 / 479 | 467 / 484 | 451 | 813 / 501 |
| 32 | 527 / 540 | 557 / 645 | 516 | 1,225 / 537 |
| 64 | 624 / 637 | 618 / 636 | 555 | 1,784 / 602 |
| 128 | 799 / 831 | 782 / 802 | 690 | 3,041 / 804 |

All times are milliseconds. Saves show the median and worst of five. The last two columns time individual commands. The first `TestCreatePost` after a schema change still takes over three seconds at 128 resources.

## Editing the form in its own package

Repeat [`go run ./internal/check related`](REFERENCE.md#edit-a-post-with-three-child-collections) alone with Go 1.27.5 and SQLite on WSL2. [Move the form next to its page](DECISIONS.md#d143-keep-a-child-form-with-its-own-page). At 128 resources the five comment edits took 861, 854, 884, 878 and 859 ms, down from [1,762–1,961 ms](#saving-with-controller-aliases). Both pages showed the new label and kept the reply. Each series of button edits changed only `app/views/comments/list.html` and `list_gen.go` in that directory.

| Resources | Controller | Index | Comment button | Focused bookmark test before / after / unchanged |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 452 / 469 | 452 / 469 | 486 / 494 | 781 / 550 / 490 |
| 32 | 554 / 572 | 547 / 561 | 581 / 640 | 1,049 / 607 / 540 |
| 64 | 641 / 647 | 637 / 654 | 673 / 682 | 1,522 / 686 / 632 |
| 128 | 851 / 863 | 824 / 873 | 861 / 884 | 2,568 / 910 / 853 |

All 60 edits, four controller repairs and 228 creation tests passed on the first run. Save times show median / worst milliseconds over five saves. The last column times individual test commands. At four resources the bookmark shares the post. At the larger sizes it belongs to another parent. Running that test for the first time at 128 resources still took over two seconds.

### What stopped compiling

Start with the same 128-resource layout as [the first related trial](#editing-related-resources). In a separate comparison before [the router change](#saving-with-controller-aliases), change the button and inspect a warm build with `go build -ldflags='-s -w' -debug-actiongraph="$graph" -o "$out" .`. Set `graph` and `out` to fresh temporary paths for each edit. Count the compiler invocations with commands in the graph. The shared form compiled 129 view packages plus the controllers. Moving the form to the child compiled the child, its parent and the controllers. An unrelated page no longer needed the changed package.

Across four builds of each prototype, median elapsed time fell from 1,583 ms (1,560–1,613) to 844 ms (807–885). These builds exclude code generation, restart and HTTP. A change to a shared layout can still reach every group.

## Changing a comment in the blog and a new app

Moving [the discussion](REFERENCE.md#write-views-as-html) kept both public pages working through a rejected submission. The separately installed journal picked up its own list, input and parent helper on both databases. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 528 / 533 | 606 / 616 | 553 / 558 | 626 / 634 |
| New app | — | — | 446 / 464 | 456 / 466 |

From an empty directory to a saved browser reply took 3.999 seconds with the matching CLI already installed.

## Spacing out retries on an open discussion

The [stream change](DECISIONS.md#d144-slow-down-after-a-short-lived-connection) alters the embedded browser code. The deployed blog passed the new retry check and the previous live discussion scenarios on SQLite and PostgreSQL 18. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 528 / 530 | 595 / 605 | 554 / 563 | 614 / 621 |
| New app | — | — | 439 / 456 | 445 / 458 |

From an empty directory to a saved browser reply took 3.759 seconds with the matching CLI already installed.

## Reading an archive during a write

[D145](DECISIONS.md#d145-start-a-sqlite-write-before-the-first-read) changes when SQLite reserves the writer. These timings cover everyday edits with the upgraded app. The contention trial uses two processes separately. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 561 / 586 | 635 / 692 | 584 / 590 | 653 / 701 |
| New app | — | — | 464 / 477 | 474 / 491 |

From an empty directory to a saved browser reply took 3.950 seconds with the matching CLI already installed.

## Serving an archive while estimates change

[Run the backfill](REFERENCE.md#keep-serving-guests-during-a-backfill) separately from other builds and timings. The trial used WSL2, Go 1.27.5, SQLite with Tram’s defaults and PostgreSQL 17.10 on a local socket. The blog and its worker shared one connection on both engines. The maintenance process had a separate pool. Each run started with 32,000 posts of 199–203 words. A maximum of 32 requests could be in flight.

For 30 seconds, schedule 25 reads and five replies per second. Clock each request from its intended start. The trial targets for the 95th percentile were 250 ms for reads and 500 ms for replies. In the table each pair is GET / POST in milliseconds. The overlap columns include requests in flight during any part of the resumed work, including pauses. Mail is the 95th percentile from scheduled reply to the local receiver reading its message.

| Database | Pause after 50 | Resume (s) | Whole run (ms) | Overlap (ms) | Overlap count | Mail (ms) |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| SQLite | No work | — | 2.4 / 6.7 | — | — | 941 |
| SQLite | None | 2.565 | **368.6** / 265.7 | **1,750.3 / 1,633.3** | 52 / 10 | 1,303 |
| SQLite | 20 ms | 15.090 | 5.2 / 12.9 | 5.4 / 13.6 | 377 / 75 | 955 |
| PostgreSQL | No work | — | 3.7 / 4.1 | — | — | 954 |
| PostgreSQL | None | 11.873 | 3.6 / 3.9 | 3.3 / 3.9 | 297 / 59 | 945 |
| PostgreSQL | 20 ms | 23.604 | 3.5 / 3.7 | 3.4 / 3.6 | 591 / 118 | 954 |

**Three misses.** Without pauses on SQLite, the whole-run GET and both overlapping groups exceeded their targets. The slowest read took 1.868 s. Only ten replies overlapped, so the 95th percentile there is the slowest one. Timing only from dispatch put the whole-run 95th percentiles at 33.0 / 27.4 ms and hid the miss. The busiest moments had already delayed dispatch. The service pool recorded 344 waits totaling 42.28 seconds across callers, compared with 99 totaling 0.17 seconds with pauses. The PostgreSQL runs each totaled under 50 ms of pool waits.

Each run served 750 articles, saved 150 replies, delivered the 150 matching notifications and emptied the queue. The service process used 1.27–1.30 CPU seconds on SQLite and 1.61–1.66 on PostgreSQL, including start and stop. This excludes the database server, maintenance and load generator. The paced runs spent about 11.8 seconds asleep across 575 commits. These are single runs in a fixed order with synthetic data, no other editors during a batch and no remote network. [D146](DECISIONS.md#d146-leave-room-for-readers-between-batches) explains the choice.

## Editing the app after the backfill trial

The [new exercise](DECISIONS.md#d146-leave-room-for-readers-between-batches) runs on request. Separately, the [burst](DECISIONS.md#d139-measure-a-reply-and-its-mail-separately) still missed the 1.5 s delivery target for Quiet. The local receiver read that message 2.682 seconds after release on SQLite and 2.328 seconds on PostgreSQL 17. Both runs verified all 306 requests and 102 deliveries. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 530 / 534 | 599 / 613 | 561 / 566 | 614 / 630 |
| New app | — | — | 452 / 461 | 454 / 469 |

From an empty directory to a saved browser reply took 3.819 seconds with the matching CLI already installed.

## Warm edits during the MySQL experiments

[These trials](DECISIONS.md#d147-keep-mysql-in-production) leave the ordinary app on SQLite. Start with the unchanged app. Run `go run ./internal/check devloop viewloop watchloop` after warming it and `go run ./internal/check benchmark` separately with the matching CLI installed. WSL2, Go 1.27.5. Each cell gives the median / worst milliseconds for five edits on the first run. The final column gives elapsed time from an empty directory to a saved browser reply.

| Trial | Controller | View | Live controller | Live view | New app live controller | New app live view | First reply |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Before adding the optional checks | 540 / 550 | 605 / 620 | 564 / 583 | 622 / 640 | 455 / 465 | 458 / 471 | 3.879 s |
| [Migration and reply](internal/check/testdata/mysql/#interrupt-a-migration-and-save-a-reply) | 558 / 621 | 619 / 638 | 566 / 569 | 624 / 641 | 460 / 468 | 447 / 470 | 4.329 s |
| [Rails handoff](internal/check/testdata/mysql/#read-a-rails-post-during-two-corrections) | 536 / 540 | 611 / 629 | 566 / 577 | 683 / 823 | 450 / 453 | 455 / 465 | 3.844 s |
| Rechecked after moving the guides | 535 / 536 | 605 / 619 | 557 / 570 | 617 / 637 | 460 / 478 | 452 / 458 | 3.836 s |
| [Unsupported URLs](REFERENCE.md#check-a-database-url) | 525 / 538 | 607 / 612 | 563 / 584 | 620 / 637 | 457 / 472 | 452 / 473 | 3.859 s |
| [Open invoices](internal/check/testdata/mysql/#count-open-invoices) before guest retries | 538 / 552 | 597 / 619 | 553 / 582 | 605 / 608 | 448 / 457 | 452 / 460 | 3.826 s |
| [Open invoices](internal/check/testdata/mysql/#count-open-invoices) after guest retries | 529 / 536 | 588 / 609 | 545 / 559 | 619 / 635 | 436 / 461 | 441 / 470 | 3.705 s |
| [Two workers and a publisher](internal/check/testdata/mysql/#publish-while-two-jobs-are-running) | 516 / 522 | 606 / 615 | 548 / 552 | 605 / 616 | 423 / 446 | 434 / 445 | 3.663 s |
| [Retry across Rails and Go](internal/check/testdata/mysql/#retry-a-guest-reply-across-the-handoff) | 543 / 546 | 599 / 615 | 547 / 583 | 602 / 631 | 428 / 429 | 437 / 458 | 3.645 s |

## Queueing a digest on publication

[The blog](REFERENCE.md#queue-a-digest-when-a-draft-is-published) can queue a digest with a reviewed draft. The daily schedule remains the default. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog and `go run ./internal/check benchmark` separately. WSL2, Go 1.27.5, SQLite. Both trials used the same job and controller code. The second included the optional MySQL exercises in a separate module. The check sets `BLOG_DIGEST_CRON=@every 24h` to keep the digest outside the measurement window.

All 60 edits passed the first time. Median / worst milliseconds over five edits in each cell follow. The last column gives the elapsed time from an empty directory to a saved browser reply with the matching CLI installed.

| Trial | Controller | View | Live controller | Live view | New app live controller | New app live view | First reply |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Before the MySQL exercises | 532 / 535 | 630 / 636 | 571 / 582 | 622 / 644 | 454 / 471 | 465 / 483 | 3.823 s |
| With both exercises | 529 / 547 | 601 / 612 | 568 / 582 | 647 / 661 | 453 / 465 | 456 / 458 | 3.976 s |

## Counting SQL during a page request

The [saved list](REFERENCE.md#count-sql-calls-on-a-page) made two driver calls with one or 20 items on each database. Adding a lookup for each title raised that to three or 22. The counter runs in tests that request it. These edit timings include the change to the generated test helpers. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 540 / 553 | 604 / 612 | 556 / 578 | 623 / 630 |
| New app | — | — | 450 / 460 | 454 / 459 |

From an empty directory to a saved browser reply took 4.028 seconds with the matching CLI already installed.

## Retrying a guest reply

The [browser check](REFERENCE.md#retry-a-guest-reply) sends one form twice and the same words on a fresh form. The retry adds no comment or notification. The blog stores an extra row per accepted form. New projects keep their original scaffold. Run `go run ./internal/check devloop viewloop watchloop` with the warm blog, then `go run ./internal/check benchmark` separately. On WSL2 with Go 1.27.5 and SQLite all 30 edits passed on the first run. Median / worst milliseconds over five edits each follow.

| App | Controller | View | Live controller | Live view |
| --- | --- | --- | --- | --- |
| Blog | 529 / 539 | 604 / 606 | 559 / 591 | 630 / 636 |
| New app | — | — | 438 / 452 | 447 / 476 |

From an empty directory to a saved browser reply took 3.752 seconds with the matching CLI already installed.

## Following a live reply

Run `go run ./internal/check devloop viewloop watchloop` on the warm blog. Run `go run ./internal/check benchmark` separately with the matching CLI installed. Each cell gives the median / worst milliseconds over five edits on WSL2, Go 1.27.5 and SQLite. The last column measures the time from an empty directory to a saved reply in Chrome. Each edit below passed on the first run.

| Trial | Controller | View | Live controller | Live view | New app live controller | New app live view | First reply |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [Chrome startup](DECISIONS.md#tell-which-browser-action-stopped) | 516 / 539 | 580 / 589 | 574 / 592 | 617 / 891 | 450 / 504 | 447 / 457 | 3.874 s |
| [Count through delivery](REFERENCE.md#count-sql-through-delivery) | 523 / 527 | 597 / 613 | 550 / 572 | 597 / 616 | 447 / 448 | 443 / 464 | 3.728 s |
| [Share a public refresh](REFERENCE.md#share-a-public-refresh) | 543 / 546 | 612 / 636 | 567 / 603 | 648 / 709 | 441 / 468 | 453 / 481 | 3.821 s |
| [Lose a mail sender](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail) | 525 / 527 | 577 / 592 | 553 / 560 | 597 / 614 | 444 / 463 | 441 / 465 | 3.808 s |
| [Check the guest form](blog/testdata/pressure/takeover_test.go) | 512 / 529 | 585 / 607 | 557 / 579 | 601 / 629 | 436 / 470 | 430 / 446 | 3.663 s |
| [Compare mail senders](REFERENCE.md#compare-mail-senders-on-postgresql) | 515 / 520 | 580 / 588 | 548 / 550 | 599 / 616 | 423 / 448 | 438 / 459 | 3.679 s |
| [Find the installed command](README.md#quick-start) | 515 / 527 | 585 / 613 | 542 / 568 | 614 / 629 | 460 / 476 | 447 / 480 | 3.709 s |
| [Read an upload on a second copy](REFERENCE.md#read-an-upload-through-a-second-copy) | 512 / 533 | 584 / 616 | 547 / 562 | 602 / 609 | 434 / 438 | 445 / 464 | 3.665 s |
| [Keep a discussion current on two servers](REFERENCE.md#keep-a-discussion-current-on-two-servers) | 525 / 544 | 630 / 659 | 560 / 574 | 603 / 608 | 441 / 448 | 455 / 462 | 3.786 s |
| [Synchronize the test responses](app/watch_test.go) | 518 / 527 | 591 / 607 | 548 / 562 | 623 / 643 | 431 / 447 | 452 / 457 | 6.962 s |
| [Compare generators](DECISIONS.md#d154-choose-what-tram-must-maintain) | 515 / 546 | 584 / 589 | 556 / 594 | 612 / 634 | 448 / 462 | 448 / 479 | 3.739 s |
| [Count SQL across reading servers](REFERENCE.md#count-sql-across-reading-servers) | 523 / 531 | 599 / 616 | 561 / 588 | 622 / 636 | 431 / 441 | 447 / 452 | 6.964 s |
| [Retry an accepted reply](REFERENCE.md#retry-an-accepted-reply-after-a-restore) | 517 / 521 | 594 / 612 | 545 / 570 | 610 / 623 | 442 / 460 | 434 / 461 | 3.767 s |
| [A saved list in two tabs](REFERENCE.md#keep-a-saved-list-open) | 520 / 525 | 628 / 635 | 547 / 555 | 625 / 631 | 439 / 447 | 447 / 453 | 3.718 s |
| [One reader among many](REFERENCE.md#check-a-private-list-as-other-accounts-grow) | 519 / 538 | 601 / 620 | 550 / 588 | 648 / 687 | 450 / 474 | 460 / 471 | 3.862 s |
| [Waiting for a confirmation](REFERENCE.md#wait-for-an-invoice-to-appear) | 515 / 519 | 608 / 625 | 546 / 561 | 611 / 632 | 436 / 443 | 448 / 466 | 3.825 s |
| [Correct a reply on the first paint](DECISIONS.md#d159-wait-for-a-saved-order-to-appear) | 514 / 526 | 596 / 603 | 600 / 607 | 676 / 717 | 441 / 456 | 447 / 463 | 3.951 s |
| [Find an older invoice](DECISIONS.md#d160-read-one-page-of-invoices) | 530 / 560 | 597 / 606 | 544 / 554 | 629 / 642 | 434 / 464 | 453 / 459 | 3.754 s |
| [Check a Rails invoice number](DECISIONS.md#d161-keep-the-original-invoice-number) | 510 / 519 | 595 / 599 | 539 / 560 | 603 / 618 | 433 / 451 | 436 / 442 | 3.716 s |
| [Restore both readers’ stories](DECISIONS.md#d162-save-a-second-story-after-a-restore) | 531 / 543 | 595 / 609 | 553 / 558 | 609 / 639 | 437 / 441 | 448 / 471 | 3.798 s |
| [Run from the app root](DECISIONS.md#d163-run-app-commands-from-the-module-root) | 510 / 518 | 594 / 601 | 548 / 559 | 635 / 637 | 440 / 450 | 457 / 474 | 3.787 s |
| [Log a canceled request](DECISIONS.md#d164-distinguish-a-canceled-request-from-a-controller-failure) | 529 / 566 | 598 / 604 | 537 / 560 | 621 / 628 | 429 / 448 | 449 / 468 | 3.746 s |
| [Queue a job for one record](REFERENCE.md#queue-work-for-one-post) | 519 / 539 | 618 / 621 | 551 / 559 | 619 / 621 | 435 / 443 | 454 / 471 | 3.748 s |
| [Start another worker](REFERENCE.md#start-another-copy-during-a-job) | 517 / 549 | 608 / 618 | 543 / 568 | 611 / 615 | 426 / 448 | 454 / 466 | 3.826 s |
| [Read while replies wait](REFERENCE.md#read-a-story-while-replies-wait) | 520 / 528 | 605 / 610 | 551 / 554 | 639 / 648 | 431 / 437 | 446 / 460 | 3.751 s |
| [Show a count](REFERENCE.md#show-how-many-comments-are-on-this-page) | 528 / 540 | 600 / 606 | 543 / 557 | 629 / 629 | 442 / 457 | 454 / 459 | 3.738 s |
| [Leave the dev server running](DECISIONS.md#d169-leave-a-large-app-open) | 512 / 513 | 594 / 596 | 546 / 552 | 624 / 637 | 443 / 443 | 442 / 460 | 3.799 s |
| [First build in watcher tests](#waiting-for-the-first-compiler-error) | 516 / 518 | 597 / 608 | 548 / 561 | 605 / 626 | 441 / 457 | 439 / 448 | 3.792 s |
| [Invoice trial on `1b967cd0`](DECISIONS.md#have-mysql-number-the-next-invoice) | 526 / 541 | 615 / 630 | 553 / 571 | 623 / 646 | 448 / 468 | 453 / 472 | 3.758 s |
| [Save a Rails invoice](internal/check/testdata/mysql/#save-a-rails-invoice-and-hand-the-next-back) | 513 / 531 | 605 / 620 | 542 / 567 | 611 / 628 | 452 / 463 | 435 / 462 | 3.841 s |
| [Repair a test during a build](REFERENCE.md#save-and-refresh) | 548 / 558 | 600 / 657 | 562 / 574 | 643 / 648 | 449 / 450 | 473 / 480 | 3.783 s |
| [Check before the next migration](DECISIONS.md#d170-stop-before-the-next-migration) | 534 / 536 | 607 / 631 | 556 / 568 | 626 / 650 | 443 / 449 | 442 / 456 | 3.764 s |
| [Compare two installations](REFERENCE.md#compare-two-installations) | 514 / 530 | 598 / 617 | 551 / 554 | 615 / 649 | 424 / 436 | 448 / 468 | 3.711 s |
| [Change a model](REFERENCE.md#change-a-date-and-a-validation-rule) | 524 / 538 | 617 / 634 | 563 / 576 | 623 / 634 | 430 / 442 | 449 / 459 | 3.883 s |
| [Find an extra model](REFERENCE.md#recover-a-model-after-a-partial-restore) | 514 / 527 | 605 / 618 | 547 / 559 | 634 / 643 | 436 / 456 | 454 / 474 | 3.860 s |
| [Time the Go command](DECISIONS.md#trace-a-running-build) | 536 / 548 | 616 / 627 | 566 / 579 | 660 / 674 | 448 / 456 | 447 / 449 | 3.741 s |
| [Follow a new reply](README.md#what-an-app-looks-like) | 522 / 542 | 611 / 625 | 550 / 558 | 632 / 639 | 438 / 464 | 451 / 463 | 3.885 s |
| [Count all replies](REFERENCE.md#count-a-quiet-story-after-five-busy-reads) | 517 / 524 | 604 / 620 | 546 / 553 | 624 / 638 | 441 / 454 | 455 / 466 | 3.744 s |
| [Check the table before caching](REFERENCE.md#check-the-table-before-caching-replies) | 517 / 521 | 606 / 609 | 548 / 577 | 621 / 632 | 436 / 442 | 444 / 457 | 3.757 s |
| [Import replies](REFERENCE.md#import-replies-while-two-readers-are-watching) | 519 / 524 | 602 / 625 | 547 / 554 | 630 / 637 | 443 / 449 | 439 / 445 | 3.732 s |
| [Alternate discussions](REFERENCE.md#alternate-between-two-discussions) | 524 / 538 | 615 / 623 | 569 / 578 | 628 / 647 | 449 / 459 | 448 / 452 | 3.942 s |
| [A commenter leaves](internal/check/testdata/mysql/#read-replies-after-a-commenter-leaves) | 520 / 523 | 602 / 619 | 549 / 554 | 612 / 632 | 435 / 442 | 447 / 454 | 3.932 s |
| [Controller form and table](REFERENCE.md#give-a-form-its-own-fields) | 524 / 535 | 613 / 620 | 550 / 560 | 617 / 637 | 425 / 442 | 436 / 442 | 3.920 s |
| [Submitted router](REFERENCE.md#check-a-change-before-testing-it) | 524 / 531 | 616 / 648 | 557 / 563 | 635 / 646 | 441 / 449 | 452 / 454 | 3.921 s |
| [Fields saved by the scaffold](REFERENCE.md#check-what-the-scaffold-saved) | 515 / 527 | 603 / 612 | 553 / 555 | 628 / 631 | 443 / 454 | 448 / 457 | 3.914 s |
| [Two writers and a saved list](REFERENCE.md#notice-a-save-from-another-device) | 516 / 535 | 598 / 604 | 548 / 587 | 631 / 638 | 447 / 449 | 453 / 460 | 3.729 s |
| [A correction during a MySQL save](internal/check/testdata/mysql/#read-a-saved-title-during-a-rails-correction) | 526 / 527 | 619 / 621 | 569 / 577 | 621 / 636 | 455 / 469 | 449 / 466 | 3.790 s |
| [Return to a saved search](REFERENCE.md#keep-a-saved-list-open) | 521 / 534 | 615 / 630 | 555 / 571 | 615 / 632 | 443 / 463 | 469 / 504 | 3.789 s |
| [Competing title edits](REFERENCE.md#check-a-title-at-the-moment-of-the-write) | 528 / 543 | 616 / 621 | 549 / 561 | 625 / 630 | 437 / 443 | 451 / 466 | 3.789 s |
| [Reading the editor’s digest](REFERENCE.md#publish-while-the-editor-digest-runs) | 514 / 519 | 600 / 607 | 546 / 558 | 624 / 629 | 429 / 448 | 448 / 455 | 3.834 s |
| [Replying during an import](REFERENCE.md#reply-during-a-rails-import) | 519 / 520 | 616 / 943 | 551 / 565 | 622 / 661 | 443 / 480 | 441 / 466 | 3.872 s |
| [Checking deployed migrations](REFERENCE.md#check-the-deployed-blogs-migration-records) | 528 / 540 | 605 / 622 | 560 / 565 | 625 / 645 | 448 / 455 | 457 / 472 | 3.739 s |
| [Recovering a checkout](AGENTS.md#how-i-run-tram) | 518 / 529 | 597 / 603 | 551 / 570 | 628 / 633 | 429 / 434 | 442 / 451 | 3.833 s |
| [Checking the active workspace](REFERENCE.md#check-which-copy-go-selected) | 521 / 526 | 600 / 620 | 546 / 560 | 619 / 639 | 442 / 449 | 448 / 466 | 3.740 s |
| [Starting a fourth copy](REFERENCE.md#start-a-fourth-copy-while-replies-wait) | 514 / 517 | 597 / 606 | 540 / 555 | 622 / 636 | 437 / 454 | 442 / 455 | 3.857 s |
| [Taking a job past a busy schedule](REFERENCE.md#keep-unrelated-schedules-moving) | 519 / 528 | 604 / 620 | 555 / 561 | 626 / 635 | 432 / 447 | 448 / 457 | 3.756 s |
| [Adding a report during the digest](REFERENCE.md#start-another-copy-during-a-job) | 533 / 537 | 608 / 647 | 552 / 569 | 630 / 641 | 445 / 455 | 450 / 456 | 3.800 s |
| [Printing a label after an upgrade](REFERENCE.md#check-a-job-left-by-the-previous-version) | 527 / 532 | 609 / 618 | 564 / 570 | 625 / 628 | 437 / 445 | 445 / 464 | 3.829 s |
| [Checking an open form](REFERENCE.md#check-a-form-across-a-deployment) | 529 / 536 | 610 / 613 | 557 / 579 | 617 / 636 | 447 / 454 | 443 / 459 | 3.807 s |
| [Saving a reply on the fourth copy](REFERENCE.md#start-a-fourth-copy-while-replies-wait) | 539 / 550 | 626 / 631 | 574 / 580 | 644 / 656 | 448 / 470 | 458 / 471 | 3.954 s |
| [Watching a reply wait for a job](REFERENCE.md#find-out-why-a-reply-is-waiting) | 535 / 564 | 606 / 611 | 550 / 562 | 628 / 640 | 444 / 473 | 450 / 456 | 3.925 s |
| [Following a reply back to a busy server](REFERENCE.md#start-a-fourth-copy-while-replies-wait) | 515 / 522 | 601 / 616 | 555 / 566 | 627 / 644 | 445 / 459 | 455 / 460 | 3.868 s |
| [Checking a title in two editions](REFERENCE.md#share-a-rule-with-an-import-preview) | 526 / 545 | 596 / 613 | 543 / 552 | 624 / 629 | 443 / 454 | 449 / 453 | 3.741 s |
| [Using the app’s tool from `tram`](#choosing-the-apps-command) | 527 / 537 | 597 / 618 | 545 / 560 | 623 / 631 | 442 / 447 | 453 / 464 | 4.819 s |
| [Adding payments after paging invoices](REFERENCE.md#add-payments-after-paging-invoices) | 518 / 524 | 602 / 615 | 546 / 553 | 615 / 637 | 440 / 448 | 453 / 465 | 4.790 s |
| [Two retries on MySQL](internal/check/testdata/mysql/#retry-a-guest-reply-across-the-handoff) | 517 / 529 | 596 / 603 | 548 / 555 | 619 / 630 | 434 / 451 | 449 / 455 | 4.858 s |
| [Retry each field the form accepts](REFERENCE.md#check-a-new-reply-field) | 523 / 543 | 624 / 642 | 572 / 575 | 651 / 794 | 444 / 450 | 448 / 463 | 4.887 s |
| [See the first page after a reply](REFERENCE.md#start-a-fourth-copy-while-replies-wait) | 535 / 538 | 636 / 676 | 574 / 588 | 637 / 713 | 462 / 478 | 451 / 472 | 4.954 s |
| [Test the archive page](REFERENCE.md#test-the-archive-page-while-another-controller-is-broken) | 539 / 625 | 614 / 627 | 582 / 594 | 665 / 671 | 464 / 501 | 457 / 513 | 5.022 s |
| [Keep the same startup options on reconnect](REFERENCE.md#keep-the-same-startup-options-on-reconnect) | 524 / 530 | 608 / 627 | 559 / 569 | 638 / 694 | 464 / 475 | 464 / 485 | 4.847 s |
| [Switch editions with a warm discussion](REFERENCE.md#switch-editions-with-a-warm-discussion) | 522 / 525 | 600 / 606 | 548 / 553 | 626 / 675 | 441 / 461 | 445 / 461 | 4.780 s |
| [Test a migration with existing rows](REFERENCE.md#test-a-migration-with-existing-rows) | 516 / 520 | 604 / 617 | 551 / 552 | 626 / 626 | 441 / 460 | 454 / 479 | 4.705 s |
| [Scaffold a child beside its parent controller](REFERENCE.md#add-citations-while-another-controller-is-broken) | 523 / 545 | 607 / 614 | 553 / 561 | 614 / 642 | 428 / 449 | 447 / 452 | 4.701 s |
| [Check pending migrations during test setup](REFERENCE.md#test-a-migration-with-existing-rows) | 515 / 525 | 598 / 618 | 545 / 572 | 621 / 636 | 460 / 471 | 451 / 475 | 4.698 s |
| [Cite one source from two posts](REFERENCE.md#cite-one-source-from-two-posts) | 521 / 528 | 603 / 605 | 547 / 551 | 617 / 640 | 441 / 454 | 435 / 466 | 4.703 s |
| [Finish a reply on another server](REFERENCE.md#finish-a-reply-on-another-server) | 524 / 531 | 606 / 617 | 552 / 599 | 630 / 635 | 436 / 456 | 448 / 460 | 4.665 s |
| [Interrupt a generated insert](REFERENCE.md#check-a-generated-create) | 517 / 523 | 614 / 621 | 552 / 568 | 624 / 626 | 444 / 460 | 452 / 463 | 4.735 s |
| [Add the partial scan check](db/insert_test.go) | 516 / 522 | 597 / 603 | 555 / 558 | 622 / 637 | 434 / 446 | 443 / 453 | 4.661 s |
| [Regenerate a reply on MySQL](internal/check/testdata/mysql/#regenerate-a-reply) | 521 / 538 | 599 / 606 | 546 / 559 | 619 / 635 | 431 / 462 | 452 / 454 | 4.682 s |
| [Edit a form on one desk](REFERENCE.md#explain-a-rejected-story-on-one-desk) | 519 / 537 | 602 / 607 | 550 / 557 | 621 / 646 | 447 / 459 | 448 / 459 | 4.820 s |
| [Prepare a fresh test database](REFERENCE.md#time-a-fresh-sqlite-test-database) | 516 / 518 | 600 / 607 | 553 / 559 | 622 / 665 | 435 / 458 | 446 / 453 | 4.796 s |
| [Switch mail services](REFERENCE.md#change-the-mail-service) | 515 / 515 | 592 / 616 | 548 / 552 | 622 / 633 | 423 / 434 | 445 / 454 | 4.680 s |
| [Keep title notices](REFERENCE.md#keep-notices-when-the-writer-changes) | 523 / 535 | 608 / 609 | 562 / 611 | 620 / 644 | 445 / 454 | 453 / 455 | 4.737 s |
| [Check the first app migration](REFERENCE.md#choose-a-migration-target) | 522 / 552 | 604 / 607 | 557 / 572 | 620 / 639 | 437 / 449 | 449 / 462 | 4.731 s |
| [Add a correction reason](REFERENCE.md#record-why-a-title-changed) | 525 / 530 | 606 / 630 | 551 / 567 | 626 / 628 | 443 / 447 | 455 / 467 | 4.683 s |
| [Read in a transaction](REFERENCE.md#read-in-a-transaction) | 522 / 531 | 606 / 622 | 551 / 560 | 620 / 645 | 448 / 472 | 454 / 474 | 4.900 s |
| [Check the migration dump](REFERENCE.md#check-what-the-migration-program-saved) | 519 / 526 | 607 / 640 | 567 / 582 | 623 / 633 | 449 / 455 | 451 / 455 | 4.710 s |
| [Keep a reservation](REFERENCE.md#keep-a-reservation-across-rollback) | 544 / 550 | 633 / 638 | 577 / 585 | 644 / 645 | 453 / 460 | 454 / 469 | 4.877 s |
| [Start migration history](REFERENCE.md#start-tram-history-on-an-inherited-database) | 524 / 535 | 607 / 622 | 563 / 572 | 625 / 632 | 448 / 453 | 448 / 461 | 4.726 s |
| [Test old stories](REFERENCE.md#test-an-inherited-database) | 522 / 526 | 612 / 636 | 554 / 570 | 621 / 630 | 452 / 454 | 442 / 462 | 4.701 s |
| [Choose one edition](REFERENCE.md#choose-one-edition) | 549 / 568 | 611 / 617 | 553 / 587 | 628 / 631 | 442 / 453 | 453 / 462 | 4.809 s |
| [Read during a migration](REFERENCE.md#restore-a-story-while-a-migration-waits) | 521 / 529 | 608 / 628 | 552 / 560 | 624 / 634 | 443 / 452 | 455 / 475 | 4.772 s |
| [Calendar in its own packages](REFERENCE.md#start-a-calendar-beside-the-news) | 518 / 522 | 609 / 626 | 553 / 565 | 625 / 629 | 437 / 453 | 447 / 461 | 4.696 s |
| [An interrupted MySQL change](internal/check/testdata/mysql/#recover-the-editors-notes) | 526 / 540 | 601 / 626 | 554 / 588 | 625 / 632 | 429 / 482 | 447 / 459 | 4.796 s |
| [What a form offers](DECISIONS.md#d226-test-what-the-button-sends) | 519 / 533 | 603 / 608 | 552 / 565 | 622 / 636 | 444 / 453 | 453 / 453 | 4.764 s |
| [A missing post](DECISIONS.md#d227-give-a-reader-a-way-back) | 535 / 556 | 613 / 619 | 561 / 566 | 626 / 629 | 455 / 461 | 456 / 459 | 4.872 s |
| [The installed starter](DECISIONS.md#d228-test-the-starter-from-this-checkout) | 531 / 545 | 607 / 611 | 559 / 601 | 628 / 634 | 448 / 455 | 447 / 459 | 3.772 s |
| [Changing reading order](DECISIONS.md#d229-count-the-calls-in-a-model-transaction) | 559 / 594 | 621 / 642 | 562 / 611 | 623 / 643 | 455 / 496 | 469 / 496 | 5.079 s |
| [Testing the registered worker](DECISIONS.md#d230-test-the-worker-the-app-registers) | 522 / 529 | 600 / 604 | 551 / 563 | 623 / 626 | 446 / 448 | 448 / 467 | 4.768 s |
| [Reading My posts with reply previews](DECISIONS.md#d231-choose-a-discussion-on-my-posts) | 523 / 529 | 611 / 612 | 551 / 558 | 642 / 650 | 440 / 449 | 454 / 454 | 4.893 s |
| [Correcting an imported discussion](DECISIONS.md#d232-move-only-the-imported-replies) | 524 / 528 | 616 / 617 | 545 / 562 | 637 / 654 | 442 / 448 | 455 / 459 | 4.753 s |
| [Refreshing a saved search](DECISIONS.md#d233-check-a-saved-search-while-typing) | 521 / 527 | 617 / 621 | 546 / 565 | 633 / 648 | 429 / 430 | 438 / 459 | 4.819 s |

From [the installed starter](DECISIONS.md#d228-test-the-starter-from-this-checkout) onward, the benchmark installs a private copy from the checkout before starting the timer. The installation for that row took 375 ms with a warm build cache. The two earlier runs that missed a broken starter, 8.104 s and 3.962 s to a reply, both used the wrong executable. Neither measures the changed starter.

The first run from an empty directory for [the form tests](DECISIONS.md#d226-test-what-the-button-sends) picked up [an older installed CLI](https://github.com/tramhq/tram/commit/98b4b33482658a2a0e615f31196f3cb4326e787f). It stopped at `tram db:migrate` reading `$tram` in `db/schema.json`, before any save timings. We checked both executables with `go version -m`. With the CLI built from the test checkout first on `PATH`, the same checkout reached a saved reply in 4.764 s. Keep the installed version and the app’s [pinned tool](DECISIONS.md#d196-run-the-apps-command-by-name) distinct.

[The first benchmark on `50ec969`](https://github.com/tramhq/tram/actions/runs/49302121500/job/151696882568) stopped after 25 seconds [starting Chrome](DECISIONS.md#tell-which-browser-action-stopped). A post and an inline reply had passed over HTTP. The check timed out before connecting to Chrome or opening the post there. It did not reach a timed save. The log cannot tell us why the connection failed. [The unchanged repeat](https://github.com/tramhq/tram/actions/runs/49302121500/job/151700220866) reached a saved browser reply in 3.655 s. Median / worst ms were 356 / 424 for the controller and 382 / 417 for the view.

On `bcf85a9` the local run from an empty directory reached a saved reply in Chrome in 3.825 seconds. The [hosted benchmark](https://github.com/tramhq/tram/actions/runs/49248399553/job/151512029976) stopped before recording a time. Checking a correction in the original frame timed out after 5.013 seconds. Two local trials [lost text to the validation alert](DECISIONS.md#d159-wait-for-a-saved-order-to-appear). The revised run checks focus during replacement with the same timeout.

## Trying another generator behind the same HTML

[Compare compiled views](DECISIONS.md#d154-choose-what-tram-must-maintain) on `6671da8`. A used the checked-in compiler. B used a trial adapter to [templ v0.3.1118](https://pkg.go.dev/github.com/a-h/templ@v0.3.1118/generator) for [one partial](blog/app/views/comments/replies.html). Each run used its matching app-pinned tool, a warm Go cache, a new blog copy on SQLite and the same post. Time five controller saves including recovery from a broken edit and five changes to the partial through `tram dev` to the expected HTTP response. WSL2, Go 1.27.5, cgo off. Median / worst in milliseconds.

| Order | Controller | Replies partial |
| --- | ---: | ---: |
| A | 550 / 571 | 720 / 731 |
| B | 574 / 584 | 730 / 769 |
| B | 551 / 564 | 742 / 773 |
| A | 569 / 586 | 735 / 761 |

All 40 saves passed the first time. The ranges overlap. The static blog grew from 330 to 334 packages and 27,611,046 to 27,723,892 bytes with the same build flags. These runs cover one translated partial. They cannot predict the cost of switching every view.

## Refreshing one discussion in a worker

Two prototypes on `f09ba72` used the same blog action and handler. Accept a reply, queue the story number in that transaction and update its title and reply count when the job runs. A used Tram's existing queue and a table of arguments. B used River v0.51.2. Both kept the original digest and mail workers. The [final change](DECISIONS.md#d165-queue-work-for-one-record) uses a column in the existing queue.

Run `go run ./internal/check watchloop` with each app and its matching CLI warm. Each cell shows median / worst milliseconds for five live edits on WSL2, Go 1.27.5 and SQLite, with idle workers. All 60 passed on the first run.

| Blog in run order | Controller | View |
| --- | --- | --- |
| Unchanged | 540 / 559 | 620 / 622 |
| A | 550 / 556 | 622 / 635 |
| B | 675 / 690 | 746 / 759 |
| B | 670 / 712 | 747 / 784 |
| A | 553 / 554 | 623 / 636 |
| Unchanged | 555 / 579 | 614 / 616 |

With `CGO_ENABLED=0` and `go -C blog build -trimpath -ldflags='-s -w'`, the static binaries were 18,960,544, 18,972,832 and 24,932,512 bytes respectively for the unchanged blog, A and B. B added 84 packages and 16 contributing modules over A. These figures measure adding a worker. They cannot predict the cost of replacing every worker or handling requests under load.

## Editing a shared form in two apps

In a private comparison on `51b2e6a` we scaffolded Post and Comment in a new Diary app. A used the six existing HTML files. For B we ported all six to [templ v0.3.1118](https://pkg.go.dev/github.com/a-h/templ@v0.3.1118/generator). Each used its own app-pinned Tram tool, warm Go cache and fresh copy on SQLite. Run `go tool tram dev`. On a post with two replies, change the index heading in the controller five times and the shared comment button in the view five times. Measure each save to the first correct HTTP response. Also read all three pages after each change. WSL2, Go 1.27.5, cgo off. Median / worst in milliseconds.

| Run order | Controller | Shared view |
| --- | ---: | ---: |
| A | 435 / 442 | 470 / 482 |
| B | 429 / 434 | 479 / 507 |
| B | 425 / 425 | 498 / 511 |
| A | 447 / 457 | 472 / 508 |

All 40 passed on the first timing run after [repairing the watcher](DECISIONS.md#d168-show-the-size-of-a-list). The earlier trial without that repair missed a view-only save. With `go build -buildvcs=false -trimpath` the small app went from 21,922,515 to 18,888,184 bytes. The original linked 103 text symbols from `html/template`, the port five. The trial covers this one small app with a warm cache.

## Leaving a large app open

Run [growth](REFERENCE.md#time-the-same-edit-as-an-app-grows) and [related](REFERENCE.md#edit-a-post-with-three-child-collections) separately. For this comparison on `1439b7a` we used the two 128-resource SQLite apps and changed only the CLI. A read sources every 25 ms. B switched to 125 ms after two quiet seconds. C used [fsnotify](DECISIONS.md#d169-leave-a-large-app-open) to request an earlier read and still checked every fifth tick. WSL2, Go 1.27.5, warm cache and cgo off.

After the first response leave the app alone for 5.47 s. Make five controller and five view edits, including a repair after a broken build. Pause about 2.5 s before each later edit. Wait for the new heading over HTTP and check the last good page during failure. Then replace a view with one of the same length and modification time and try a second rename with identical bytes. Require one reload for the new heading and none for the unchanged content.

| App and run order | Median / worst save (ms) | First (ms) | Same time and size (ms) | Idle CPU early / late (ms/s) |
| --- | ---: | ---: | ---: | ---: |
| Related A | 826 / 858 | 831 | 808 | 350 / 352 |
| Related B | 886 / 916 | 885 | 830 | 332 / 65 |
| Related C | 827 / 871 | 871 | 820 | 74 / 74 |
| Unrelated C | 784 / 807 | 792 | 777 | 68 / 70 |
| Unrelated B | 822 / 890 | 823 | 802 | 298 / 60 |
| Unrelated A | 771 / 823 | 823 | 743 | 314 / 312 |

All 66 timed saves passed on the first attempt. Median and worst cover the ten regular saves in each row. Each C run used 146 directory watches. Sum user and system time for the dev CLI alone from `/proc/<pid>/stat`. Split each idle interval at 2.15 s and divide each total by its own elapsed time. At 100 ticks per second, small differences carry little weight. One run per combination. No requests, builds or child CPU in the idle windows.

In a separate blog trial on `f9bcf9d`, C reduced the median idle cost from 5.25% to 1.5% of one CPU over three four-second samples. Source checks fell from 160 to 32 per sample. A fixed 125 ms poll also made 32 checks but missed the final empty file in the time allowed by `TestWatchCoalescesPartialSaves`. The first test for B expected a diagnostic on the first tick. Allowing the second read that confirms an edit fixed the test. No save timings were discarded.

**With the app’s pinned tool.** We built both fixtures again with [the same watcher as the blog](internal/dev/watch.go) and required the running executable to match `go tool -n tram`. In the related app the median / worst was 836 / 857 ms, with 827 ms for the replacement with the same size and timestamp. In the unrelated app it was 782 / 807 ms and 753 ms respectively. Idle CPU early / late was 80 / 64 and 71 / 67 ms/s. All 22 passed on the first timing run. Each app made 12 build attempts after startup, including the expected failed build. An earlier setup check of scratch space stopped when a temporary directory disappeared during the count. It ran again before creating either app.

### Waiting for the first compiler error

On `1b967cd0`, the [first hosted race job](https://github.com/tramhq/tram/actions/runs/49281465848/job/151625091361) hit the minute limit waiting for `undefined: badFirstEdit` in [TestWatch](internal/dev/dev_test.go). It printed only the expected missing directory error. The runner reported a cache miss. Its log cannot tell us what was running at the deadline.

On WSL2 with Go 1.27.5, we kept the module cache and started each trial with an [empty build cache](CONTRIBUTING.md#repeated-local-builds). The framework’s SQLite race suite passed on four CPUs. Sampling showed the first watcher build running for at least 26 seconds. To make four cold builds compete for two CPUs, use two allowed CPU numbers here.

```sh
GOMAXPROCS=4 CGO_ENABLED=1 TRAM_TEST_POSTGRES_URL= taskset -c 0-1 go test -race -count=1 \
  -run '^(TestGenerateMigrationAdd|TestWatch|TestViewDiagnostics|TestBookmark)$' \
  ./cmd/tram ./internal/dev ./internal/generate ./internal/project
```

At 60.81 s the original test failed with the same message. Sampling the child processes showed the broken source in both `main.go` and Go’s overlay. Four builds were still compiling `modernc.org/libc` just before the timeout. On the same command after the [setup change](DECISIONS.md#d169-leave-a-large-app-open), the router build took about 91 seconds. We saw the build of the repaired app 658 ms after the first sample of the broken one. The test passed, including the 503 while the app was broken. The whole command took 144 seconds. These are cold test runs with competing builds. Measure [warm edits](#following-a-live-reply) separately.

### Fixing one test in a large app

[Run the related exercise](REFERENCE.md#edit-a-post-with-three-child-collections). After five button edits an empty test blocks a sixth. Check the last good post, then save only `app/views/comments/repair_test.go`. Stop the clock at the new label on the post. Check the label and saved reply on both pages.

On `5bd99b4` with this check restricted to four resources, all 15 ordinary edits passed in 421–496 ms. After the test repair, `/posts/1` timed out waiting for the label at 30 seconds. All four creation tests passed.

[The updated watcher](DECISIONS.md#recover-after-saving-a-test) passed all 64 edits and all 228 creation tests. WSL2, Go 1.27.5, SQLite, cgo off. Median / worst ms over five ordinary saves, then one repair. The bookmark column times separate test commands.

| Resources | Controller | Index | Comment button | Test repair | Bookmark test before / after / unchanged |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 4 | 451 / 492 | 456 / 459 | 478 / 492 | 499 | 680 / 535 / 485 |
| 32 | 523 / 536 | 546 / 552 | 554 / 571 | 579 | 993 / 593 / 552 |
| 64 | 628 / 642 | 625 / 633 | 653 / 656 | 695 | 1,459 / 675 / 609 |
| 128 | 821 / 839 | 803 / 809 | 827 / 843 | 879 | 2,478 / 900 / 842 |

**Two misses in separate trials.** Repeat the [two pinned apps](#leaving-a-large-app-open) at 128 resources. The first version that recovered successive failures passed 22 ordinary saves. Median / worst ms were 829 / 861 and 770 / 790. Replacements keeping size and timestamp took 799 and 761 ms.

1. Add a route test in `app/views/bookmark31s/url31_test.go` to the 129 test files in the related app. Empty it, change a heading and confirm the diagnostic and old page. Wait 2.475 s. Restoring just the test took **1,033 ms** to reach HTTP. Generation began at 243 ms including a 0.09 ms write. Generation, build, startup and response took 19, 756, 11 and 3 ms. We stopped. After letting test notifications wake an earlier check, generation began at 70 ms. All ten repairs below passed with the pause increasing by 26 ms each time. The larger set adds 32 tests per view package to the original 129.
2. After that change the second ordinary index save took **1,001.15 ms**. We stopped after seven edits. The first six took 837, 841, 824, 925, 886 and 958 ms. Generation began at 43 ms and took 20 ms. The build phase took 923 ms, startup 12 ms and response another 4 ms. No extra builds. After 47 s the same edit on unchanged code took **819.52 ms**, including a 745 ms build. The log cannot separate file checks from Go work within that phase. All 11 saves in that repeat and all 11 in the unrelated app passed. Median / worst ms were 815 / 859 and 763 / 796. Replacements took 796 and 750 ms.

| Files ending in `_test.go` | Repair times (ms) |
| ---: | --- |
| 130 | 846, 847, 858, 824, 842 |
| 4,225 | 904, 875, 869, 890, 859 |

**Idle cost before the timing fix.** CLI CPU in ms per second over four quiet seconds per state. One run per row, no builds in the samples. On `e4995a2` we needed a controller edit after the test repair. An unrelated test comment during a controller error caused one extra attempt on the first repair version.

| Test files | CLI | Healthy | Controller error | Empty test | After repair |
| ---: | --- | ---: | ---: | ---: | ---: |
| 130 | `e4995a2` | 77 | 75 | 75 | 75 |
| 4,225 | `e4995a2` | 100 | 100 | 102 | 102 |
| 4,225 | Before timing fix | 102 | 155 | 155 | 102 |
| 130 | Before timing fix | 77 | 77 | 77 | 75 |

Setup failures before measurements included a closed file descriptor while counting watches, a misplaced module check in a seed directory and a shell starting outside the intended checkout. We verified the inputs and working directory and counted live watches before continuing.

### Changing one model

Create the [128 related resources](REFERENCE.md#edit-a-post-with-three-child-collections). With `go tool tram dev` warm and one post saved, replace `2 Jan 2006, 15:04 UTC` in `Post.Published` with `Published at 2006-01-02 15:04:05 UTC`. Change only `app/models/post.go`. Time the write until a GET to `/posts` returns the new date prefix in its `time` element. Check which packages [Go compiled](#editing-the-form-in-its-own-package).

WSL2, Go 1.27.5, SQLite, cgo off, watcher from `d041548`. Separate copies of the same app with the same module files. Each save missed the second. Milliseconds, including the write.

| Trial | To generation | Generate | Build | Startup | After swap | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| With action graph | 31 | 21 | 2,298 | 12 | 4 | 2,365 |
| Unchanged repeat | 40 | 19 | 2,280 | 12 | 6 | 2,357 |
| Without graph | 30 | 19 | 2,223 | 11 | 5 | 2,289 |

The two traces showed 131 app packages compiling. Only the model package changed its output. All 128 resource views rebuilt, including `app/views/bookmark01s`, which uses a different post type. The first build action to link took 1,894 and 1,874 ms. Linking took another 310 and 313 ms. The controller, index and comment button edits took 869, 826 and 871 ms in a separate trial. They recompiled two or three packages each. These runs cannot explain the [earlier view miss](#fixing-one-test-in-a-large-app).

### Timing two model edits

[Run both edits](REFERENCE.md#change-a-date-and-a-validation-rule) on the same warm server at each size. WSL2, Go 1.27.5, SQLite, cgo off. No action graph. Start before the write and stop at the changed article date or new form error. Times in ms, rounded separately. Each run used fresh apps. Only a historical timing note changed between runs.

| Resources | Date | Validation | Repeat date | Repeat validation |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 558 | 597 | 571 | 622 |
| 32 | 922 | 950 | 905 | 945 |
| 64 | 1,332 | 1,402 | 1,358 | 1,379 |
| 128 | 2,235 | 2,352 | 2,257 | 2,378 |

All eight slow saves spent over a second in the build alone. At 64 resources the builds took 1,287 and 1,345 ms and at 128 they took 2,168 and 2,274 ms. On repeat those pairs were 1,301 and 1,328 ms, then 2,180 and 2,310 ms. All 228 creation tests passed in each run. Both commands exited with failure at the deadline check. This finds two failing sizes on one machine. It does not establish a safe resource count.

### Which packages rebuilt?

Two private trials on copies of the same 128-resource app. Same WSL2 and SQLite setup. Each started with a warm page. All edits reached HTTP. Only the publishing package’s date edit in this table met the one-second limit.

| Arrangement | Edit | To generation | Generate | Build | Startup | After swap | Total ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Generated type aliases | Date | 31 | 21 | 1,463 | 11 | 2 | 1,528 |
| Unchanged repeat | Date | 31 | 20 | 1,504 | 12 | 5 | 1,572 |
| Without graph | Date | 46 | 19 | 1,443 | 11 | 6 | 1,524 |
| Publishing package | Date | 33 | 21 | 877 | 12 | 3 | 946 |
| Publishing package | Validation | 45 | 20 | 1,253 | 12 | 7 | 1,337 |
| Unchanged repeat | Validation | 33 | 21 | 1,237 | 11 | 7 | 1,310 |

With aliases, direct imports of the model package fell from 130 to 35. Both traces showed 36 packages compiling. The model, controller and link actions in order took 481, 294 and 297 ms, then 495, 298 and 328 ms. Moving the family instead left only nine packages compiling on a rule change. The router alone took 303 and 313 ms.

**Try blank lines.** In the moved app, insert three empty lines before `Published` to move it from line 19 to 22 as the validation edit did. Compare stripped builds in the same directory using [Go’s content IDs](https://go.dev/src/cmd/go/internal/work/buildid.go). The same eight packages changed output as for the actual rule. The router build ID matched the one from the rule change. Three empty lines after the method changed none. Two versions of the rule with identical byte counts differed too. The one leaving `Published` on line 19 changed only the model package’s output. This is one Go version. No one should have to preserve line numbers to get a quick refresh.

### Reading the lead from another edition

Move the four publishing controllers and their tests too. Let the root router call one generated function per resource in order. On a fresh copy for each edit, collect the same Go build graph. The date and validation edits passed once. The validation edit left 9 ms to spare.

| Who uses publishing? | Edit | To generation | Generate | Build | Startup | After swap | Total ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Publishing only | Date | 43 | 21 | 599 | 11 | 4 | 678 |
| Publishing only | Validation | 45 | 20 | 907 | 11 | 7 | 991 |
| Also a regional controller | Validation | 24 | 21 | 1,078 | 11 | 3 | 1,137 |
| Unchanged repeat | Validation | 31 | 22 | 1,100 | 11 | 4 | 1,168 |

When the regional controller read the lead story to compare titles, Go compiled the large controller package again in 272 and 279 ms. The root router still took 237 and 241 ms for a redirect and 129 calls including Pages. The 124 other resource views stayed cached. The tested comparison rejected a duplicate, allowed a different title and worked with no lead story. [D172](DECISIONS.md#d172-change-one-model-in-a-large-app) describes the cost of moving the app and moving back.

### Sharing a rule between two editions

Two more private trials on [the same 128-resource app](#reading-the-lead-from-another-edition), WSL2 and Go 1.27.5. The Post01 controller compared a proposed headline with the lead story. A duplicate failed and a different title passed. Each save started from a fresh copy with a warm server. All reached the changed HTTP result. Milliseconds, rounded separately.

| Approach | Edit | To generation | Generate | Build | Startup | After swap | Total |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Group adjacent registrations | Validation | 33 | 22 | 907 | 11 | 7 | 980 |
| Without graph | Validation | 22 | 21 | 890 | 12 | 3 | 948 |
| Group adjacent registrations | Date | 41 | 21 | 779 | 11 | 4 | 857 |
| Shared Go functions | Date | 35 | 18 | 970 | 11 | 6 | 1,039 |
| Shared Go functions | Validation | 29 | 21 | 2,363 | 11 | 4 | 2,428 |
| Without graph | Date | 41 | 19 | 945 | 11 | 3 | 1,019 |
| Without graph | Validation | 32 | 20 | 2,366 | 11 | 2 | 2,431 |

**Group the routes.** Call three functions in the root instead of 129 by grouping consecutive registrations from the same package. All 290 method and path pairs stayed in order, including in a trial with interleaved declarations. Adding Citation preserved the order of all 292. Go had inlined many individual functions into the root. On the rule edit, compiling it fell from 237–241 ms to 29 ms. The [27-file move and rollback problem](DECISIONS.md#d172-change-one-model-in-a-large-app) remain. The narrowest pass had under 20 ms to spare.

**Share the app’s rules instead.** In another copy, let the two models call `housestyle.Published(r.CreatedAt)` and `housestyle.ValidateStory(p.Title, p.Body)` in `app/housestyle/story.go`. All 130 controller tests and the ordinary Citation scaffold passed. All four saves missed a second. The date change rebuilt two packages including 491 ms in models. The validation edit moved the next function by three lines. The compiled model output changed and 134 packages compiled, including all 128 views. The repeats used the same edits without graph tracing. No new convention.

**Try to move fewer files.** In one more trial we moved only four model sources. Generated type aliases in `app/models` kept the original imports. The rule change still compiled all 128 views. At the same path, inserting three comment lines instead of the rule gave the same `app/models` package output and the same build inputs and outputs for every view. Only the moved `publishing` package had different output. The date edit compiled two packages. These were build comparisons only. Methods on a moved query type also had to move.

### Changing one rule for two editions

On WSL2, Go 1.27.5 and SQLite with cgo off, [the public check](REFERENCE.md#change-a-date-and-a-validation-rule) again passed all 228 creation tests and failed on four saves. Date and validation in ms, then the same edits on fresh apps.

| Resources | Date | Validation | Repeat date | Repeat validation |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 560 | 586 | 556 | 622 |
| 32 | 907 | 949 | 911 | 942 |
| 64 | 1,381 | 1,371 | 1,359 | 1,431 |
| 128 | 2,284 | 2,330 | 2,262 | 2,328 |

All eight misses spent over a second in `go build` alone. At 64 the command took 1,329 and 1,327 ms, then 1,307 and 1,371. At 128 it took 2,199 and 2,228 ms, then 2,187 and 2,239.

**Two private comparisons.** Keep [the regional desk’s read of the lead story](#reading-the-lead-from-another-edition) at 128 resources. Both models share two functions in separate files. First return `db.Invalid` directly. Then return the first problem as plain text so a separate importer can use the rule. Another package converts the problem to `db.Invalid` for the website.

Save the date format, then the three-line validation. In another copy at the date step add one line of Go documentation above the function along with the rule. From write to first changed HTTP response, ms. The second desk followed within a millisecond. Both rejected two trimmed code points, kept the form values and saved three-code-point titles. We checked both tables.

| Shared code | Date | Rule | Rule with comment | Repeat date | Repeat rule | Repeat with comment |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| One package | 1,012 | 1,012 | 2,336 | 1,027 | 984 | 2,354 |
| Also used by an importer | 527 | 530 | 2,377 | 519 | 505 | 2,269 |

Both 1,012 ms saves missed before the server swap finished. In the importer case, `go build` took 435 and 437 ms, then 446 and 430. With the comment it took 2,285 and 2,179. Separate build graphs showed only the two small packages compiling on the ordinary edits. The comment changed build inputs for all 128 resource views.

An independent maintainer used private functions in `app/models/desks.go` and changed two callers. Their tests passed. We did not time that approach. Sharing with the importer took five files and 61 lines up from two files and 42 lines before the edits. Adding Citation and restoring the web methods both passed 131 tests. Removing the shared package broke the importer while the website still built. Keep the package while another program needs it. Leave [the scaffold and the budget](DECISIONS.md#d172-change-one-model-in-a-large-app) alone.

### Editing a shared title rule

On [`f0d9c5b`](https://github.com/tramhq/tram/commit/f0d9c5b160355d5278ab6dab2da27d3bfbcdc3cd), WSL2, Go 1.27.5, SQLite and cgo off, [the ordinary model edits](REFERENCE.md#change-a-date-and-a-validation-rule) passed all 228 creation tests. The date and validation saves took 568 and 603 ms at four resources, then 901 and 943 at 32. At 64 they missed at 1,352 and 1,379 ms, then at 128 at 2,245 and 2,310. The build command alone took 1,292, 1,325, 2,156 and 2,223 ms on those four misses.

**Revisit [the maintainer’s change](#changing-one-rule-for-two-editions).** Use fresh copies of the inherited 128-resource journal with a lead story and a regional edition. Keep the regional controller’s lookup of the lead. Save a three-character title rule, then try the same change from the same starting point with a one-line explanation above the private function. Time from the write until the first changed HTTP response, then check the second form. Milliseconds, one run each.

| Where the check lives | First desk | Both desks | Inside `go build` |
| --- | ---: | ---: | ---: |
| `app/models/desks.go` | 2,312 | 2,313 | 2,219 |
| Same with a comment | 2,318 | 2,319 | 2,236 |
| `app/models/press/title.go` | 527 | 527 | 438 |
| Same with a comment | 524 | 525 | 442 |

The same desk tests passed on both layouts. The second also shared date formatting with a separate import preview. In separate build graphs both direct edits compiled 133 app packages. Both private title edits compiled two. The web adapter’s output ID stayed the same. Putting the comment above the exported `Problem` instead compiled 133 packages including all 128 views. We did not time that control through HTTP.

[Run the smaller example](REFERENCE.md#share-a-rule-with-an-import-preview) with fresh scaffolds. It keeps the two consumers, omits the lead lookup and leaves date formatting alone. With the private comment in place, the first desk showed the new error in 516 ms. An independent run took 514 ms. Both passed the 128 creation tests.

In the independent check on the same revision of the exercise, the ordinary date and validation edits took 555 and 590 ms at four resources, 879 and 947 at 32, 1,327 and 1,387 at 64 and 2,226 and 2,354 at 128. The builds alone took 1,285, 1,320, 2,147 and 2,279 ms on the four misses. All 228 creation tests passed. No deadline was retried.

### Repeating the empty-directory check

On [main after the model exercise](https://github.com/tramhq/tram/commit/edb2dae19cdfbf6d400397b758413d2dd94eaf56) the [first benchmark](https://github.com/tramhq/tram/actions/runs/49309629417/job/151723367758) reached a saved browser reply in 27.319 s and missed four Linux saves. Controller saves 1, 2 and 5 took 1,467, 1,134 and 1,080 ms. The first and fifth builds took 1,415 and 1,052 ms. The second write took 364 ms of the 409 ms before generation and its build took 715 ms. The watcher twice saw an incomplete Go file as well as the deliberate broken heading before the fifth save. View save 2 took 1,112 ms with 575 ms in generation and 515 ms in the build. The same tree on the PR peaked at 543 ms in this job. We could not explain the delays across those steps.

[Repeating the job unchanged](https://github.com/tramhq/tram/actions/runs/49309629417/job/151727722224) took 30.870 s to the saved reply. The second controller save missed again at 1,787 ms. Of the 327 ms before generation, the write alone took 320 ms. Generation took 1 ms, the build 1,452 ms, startup 5 ms and the time from swap to HTTP 2 ms. The other nine passed. This time the log showed only the intended compiler error. The new growth exercise does not run in this job.

[A second unchanged repeat](https://github.com/tramhq/tram/actions/runs/49309629417/job/151730616862) took 4.743 s to the saved reply. All ten edits passed. The slowest controller save took 532 ms and the slowest view save took 512 ms. Even removing the source write from each failure above would leave four misses. The build interval includes preparation and a final check of the source tree. We lack the time spent inside the Go command on these runs.

### Timing the build command

On WSL2 with Go 1.27.5, [run the trace](DECISIONS.md#trace-a-running-build) separately after the [normal checks](#following-a-live-reply). The controller saves took 556, 537, 560, 556 and 552 ms including the last repair. View saves took 628, 640, 656, 641 and 666 ms. All ten graphs were readable. The link action ranged from 306 to 323 ms. These saves cannot explain the [earlier hosted misses](#repeating-the-empty-directory-check).

An independent trial used a wrapper to mark the start and end of the command on both overlay paths. It tried a superseded build, cancellation and a compiler error. The next successful child reported its own times. The parts added up to the build interval before rounding. Only the live checks requested them.

### Connecting to Chrome on the first live page

After [timing the build command](#timing-the-build-command), [the first Phase 3 run on `4959890`](https://github.com/tramhq/tram/actions/runs/49317786603/job/151752423985) stopped on standalone SQLite with the memory cache. The race checks had passed. Chrome startup timed out after 25.003 seconds before connecting or opening the page. The [startup diagnostic](DECISIONS.md#tell-which-browser-action-stopped) cannot tell us why. [The unchanged job](https://github.com/tramhq/tram/actions/runs/49317786603/job/151758085932) passed the race checks and Phase 3 on both databases, including container replacement.

On `9f6a331` the [new app check](https://github.com/tramhq/tram/actions/runs/49321913039/job/151767255106) stopped on the post page while starting Chrome. The HTTP submissions had passed. The browser connection was still missing at 26.006 seconds. No save had been timed. The [same check on the same commit](https://github.com/tramhq/tram/actions/runs/49321913039/job/151769495864) reached a saved browser reply in 20.186 s. Median / worst ms were 384 / 394 for the controller and 389 / 398 for the view. Of that 20.186 s, 17.794 s elapsed between logging the standalone build command and confirming the saved browser reply. This interval includes the build, startup, HTTP and browser work. We cannot assign all of it to Chrome.

## Checking the active Go workspace

How much could a [workspace check](DECISIONS.md#d188-check-the-app-in-the-go-workspace) add to CLI startup? Run `generate --check` through three local executables in rotation in the same small app. Median / worst milliseconds over 20 warm runs each, WSL2, Go 1.27.5. These were prototypes comparing directories. The final check also compares the module path.

| Go workspace | Earlier CLI | Ask Go which modules are active | Read the file with x/mod |
| --- | --- | --- | --- |
| `GOWORK=off` | 3.51 / 3.71 | 3.40 / 3.59 | 3.37 / 3.65 |
| None found | 3.71 / 4.01 | 61.61 / 67.41 | 62.49 / 67.42 |
| App, sibling and framework | 3.72 / 3.89 | 118.84 / 123.65 | 61.26 / 65.54 |

Both tried `go env GOWORK` unless explicitly off. The first then used `go list -m` in a workspace. Using only `go list -m` took 62.38 / 65.12 ms in the workspace in a second comparison over ten runs. That lost a [recovery path](DECISIONS.md#d188-check-the-app-in-the-go-workspace). Reading the file missed a Go overlay. No app build, outer `go tool` invocation or editor saves in these figures. Starting `tram dev` runs the check once. A save skips it.

## Choosing the app’s command

In the [reference blog](blog/), run each command once to warm it, then seven times, rotating the order of the three columns each round. The table gives median wall time in milliseconds on WSL2 with Go 1.27.5, cgo off and `GOWORK=off`. Compare [the previous CLI](https://github.com/tramhq/tram/commit/7fcfbdc5a30a718ea5f36817724093830586ec2d) with [the new command](DECISIONS.md#d196-run-the-apps-command-by-name) built from the same base.

| Arguments | Previous `go tool tram` | Current `go tool tram` | Installed `tram` |
| --- | ---: | ---: | ---: |
| `routes` | 133.7 | 131.4 | 134.2 |
| `generate --check` | 142.1 | 142.6 | 143.8 |
| `--help` | 131.7 | 131.7 | 2.6 |

The installed command answers help itself. For the other two commands it asks Go to run the app’s tool. [Looking up the tool again](DECISIONS.md#start-without-a-checkout) previously more than doubled the time to list routes. These runs cover warm startup, separate from an install or a live edit.

## Embedding the Journal icons

On `fb79f42` with WSL2, Go 1.27.5 and SQLite, run `go run ./internal/check devloop viewloop watchloop`. Each pair gives the median and worst time in milliseconds over five saves.

| Run | Controller | View |
| --- | ---: | ---: |
| Direct | 568 / 973 | 678 / 722 |
| Live | 617 / 643 | 678 / 1,152 |
| Separate `watchtrace` | 578 / 611 | 668 / 693 |
| Unchanged `watchloop` repeat | 562 / 631 | 653 / 906 |
| New app in `benchmark` | 461 / 484 | 464 / 488 |

The first live view save by rename missed one second. Generation took 3 ms, the Go command took 1,109 ms and startup took 8 ms. The [separate trace](DECISIONS.md#trace-a-running-build) and unchanged repeat did not reproduce the delay. The empty-directory benchmark took 4.903 s to save a reply in Chrome.

The [Journal icons](blog/icons.go) are embedded at build time. Restart `tram dev` after changing only an SVG or PNG.

On [the first hosted benchmark on main](https://github.com/tramhq/tram/actions/runs/49459950807/job/152254253737) the new app saved its first browser reply in 18.006 s. Controller save 1 and view saves 2, 3 and 4 took 1,063, 2,462, 1,410 and 1,712 ms. Writing the file took 609, 1,640, 352 and 628 ms respectively. Go builds took 424, 421, 418 and 464 ms. The longest build phase included another 624 ms before Go started. The log doesn’t explain the file delays. [The unchanged repeat](https://github.com/tramhq/tram/actions/runs/49459950807/job/152255114224) took 15.078 s to save a reply. Median / worst were 400 / 405 ms for controllers and 392 / 394 ms for views.

## Timing controller packages

Use the [related app](REFERENCE.md#edit-a-post-with-three-child-collections) with 128 resources and the starter Pages route. For each row start with a fresh copy after [the schema check](internal/check/related.go). Leave Pages in place. For four resources, move posts, comments, reviews and bookmarks into `app/controllers/publishing`, change their Go package to `publishing` and set [`ControllerPackage`](REFERENCE.md#test-the-archive-page-while-another-controller-is-broken) on those routes. For 128, do this for all 32 families. Regenerate and check for drift. Run `go test -count=1 ./app/controllers -run '^TestCreatePost$'` and warm the app.

In one `tram dev` session per layout, make the five [controller heading edits](internal/check/watchloop.go) to `posts.go` in its new location. Replace the file on the first edit. After the fourth, break the build and check the old page. Repair it on the fifth edit. Time each write until the changed response arrives. Recheck generated output.

| Resources moved | How the registration names the controller | Five saves to HTTP in ms | Of that, time in `go build` in ms |
| ---: | --- | --- | --- |
| 0 | Existing Go aliases | 940, 944, 989, 903, 875 | 846, 858, 905, 805, 800 |
| 4 | Direct import | 655, 662, 619, 620, 614 | 549, 555, 527, 520, 531 |
| 128 | Direct import | **1152, 1188, 1167, 1136, 1162** | 1058, 1096, 1086, 1051, 1089 |
| 4 | Go aliases in the new package’s router | 571, 578, 584, 555, 572 | 489, 490, 496, 482, 496 |
| 128 | Go aliases in the new package’s router | 873, 860, 845, 864, 827 | 773, 782, 751, 766, 753 |

December 15, 2026. Private trials on [the same base](https://github.com/tramhq/tram/commit/14ad0f9b00716b29c8caa6882c5b8178807631b9), WSL2, Go 1.27.5, cgo off, SQLite. Every direct import save with 128 moved missed the second in `go build` alone. Generation took 19–20 ms. No unchanged repeat. In separate [build traces](#editing-the-form-in-its-own-package) of one more heading change, compiling those controllers took about 273 ms in either layout. Recompiling registrations took another 335 ms with a direct import. With [aliases](DECISIONS.md#d142-keep-the-router-when-only-a-controller-body-changes), Go rebuilt the aliases in 43 ms and reused both registrations. These trials predate the final output checks. [Model edits](#changing-one-model) have different costs.

### Rechecking edits after controller packages

Run [the model exercise](REFERENCE.md#change-a-date-and-a-validation-rule) on [the build with controller packages](https://github.com/tramhq/tram/commit/98c859a5cac89161bdb0b549f83483cbda44ff56) without moving any models or controllers. December 15, 2026, Linux on WSL2, Go 1.27.5, cgo off, SQLite. One save per edit, date first, in each warm app.

| Resources | Date to HTTP in ms | Title rule to HTTP in ms |
| ---: | ---: | ---: |
| 4 | 558 | 593 |
| 32 | 912 | 968 |
| 64 | **1344** | **1390** |
| 128 | **2239** | **2281** |

All 228 creation tests passed. `go build` alone took 1278 and 1322 ms at 64, then 2169 and 2203 ms at 128. Generation took 10, 10, 20 and 19 ms on those saves. No repeats. Moving controllers can [isolate a test](REFERENCE.md#add-citations-while-another-controller-is-broken). The test still needs its models to compile.

### A regional reader after grouping the models

Repeat [the journal exercise](REFERENCE.md#edit-a-post-with-three-child-collections) with [the new child scaffold](https://github.com/tramhq/tram/commit/fb031c7c561782913ce1433339aca770c8387c1b). In a private prototype we taught the generator just one destination for Post, Comment, Review and Bookmark. The controller layout still came from the routes. The regional desk read the latest lead story with `publishing.Posts().Last(ctx)`. We then moved only that reader out of the shared controller package.

| Regional controller, 128 resources | Date to HTTP in ms | Rule to HTTP in ms | Of that, `go build` in ms |
| --- | ---: | ---: | ---: |
| Shared, with build trace | 853 | **1242** | 1141 |
| Separate, with build trace | 687 | **1045** | 951 |
| Separate, trace off | 684 | **1024** | 942 |

December 15, 2026. WSL2, Go 1.27.5, cgo off, SQLite. One warmed session per row, [same two edits](REFERENCE.md#change-a-date-and-a-validation-rule) in `app/models/publishing/post.go`. Each trace showed four views recompiling. For the rule, moving the reader replaced 280 ms in the shared controllers with 31 ms in the regional package. The root router still took 294 ms and linking took 253 ms. Removing the trace did not account for the miss.

Before the move a regional model error stopped both publishing tests. After it, with two unrelated models broken, adding Citation and running both tests worked. The full build failed on both edits until we repaired them. This took 26 editable files for the first move and two more for the reader. Only the prototype understood the new paths. [Model placement](DECISIONS.md#d172-change-one-model-in-a-large-app) is still open.

On a small copy we tried [gopls v0.25.0](https://go.dev/gopls/release/v0.25.0#move-declaration) first. From the root of a **disposable** `example.com/blog` with Post and Comment, run `gopls move_decl -pkg example.com/blog/app/models Post Posts app/models/publishing/post.go`. It [edits files in place](https://github.com/golang/tools/blob/gopls/v0.25.0/gopls/internal/cmd/move_decl.go). The new file mixed handwritten and generated code. Go callers changed, HTML sources did not. Tests passed. After `go tool tram generate`, `generate --check` passed and the build failed on missing validation methods. Restore the whole copy. For the prototype we kept just the edits to handwritten Go callers, moved the original methods, fixed one import alias and updated the HTML signatures. Only Tram wrote generated files.

### Changing a model after protecting inserts

Run [the same two edits](REFERENCE.md#change-a-date-and-a-validation-rule) with `go run ./internal/check modelgrowth` on [the previous build](https://github.com/tramhq/tram/commit/dae7f992cd9c7488aa5107df2993f7ab67473db9) and then with [the generated write](DECISIONS.md#d209-read-the-new-record-before-committing). December 15, 2026. Linux on WSL2, Go 1.27.5, cgo off, SQLite, one warm session at each size. Each pair gives the date change followed by the title rule in milliseconds. The log separates build time on misses.

| Resources | Previous save to HTTP | New save to HTTP | Previous Go build | New Go build |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 560 / 612 | 566 / 615 | — | — |
| 32 | 920 / 944 | 908 / 940 | — | — |
| 64 | **1353** / **1382** | **1395** / **1430** | 1295 / 1332 | 1327 / 1385 |
| 128 | **2278** / **2306** | **2357** / **2366** | 2188 / 2222 | 2273 / 2293 |

Each run passed all 228 creation tests and failed the one-second requirement on both saves at 64 and 128 resources. On those eight saves generation took 9–21 ms. Go compilation and linking alone exceeded the limit on each miss. The rounded values on the new version were 42–79 ms higher on those four edits. No repeats. A single run on each version cannot establish the cost of the new generic call.

## Changing one form in a large journal

December 15, 2026. WSL2, Go 1.27.5, cgo off, SQLite. Each save starts before the file write and ends on the first changed HTTP response. Times in milliseconds. Start from [the previous tool](https://github.com/tramhq/tram/commit/5f62313143a53a6eeff2563a10e0dac248b41c58).

**What changes when a desk adds a method?** In a private journal the publishing controller checked a short title before processing a form. A second desk compared its title with the lead story. We inserted a method above `PostsController.Create` and called it in that action. Keep the model locations. Compare the original calls and an [ordered array](DECISIONS.md#d211-edit-a-form-on-one-desk) with one warm save on each, then repeat each edit on a fresh copy without tracing Go’s build.

| Resources | Registration | Traced save | Root compile in trace | Save without trace | Go build without trace |
| ---: | --- | ---: | ---: | ---: | ---: |
| 128 | Calls | 939 | 294 | 929 | 860 |
| 128 | Array | 771 | 127 | 762 | 679 |
| 192 | Calls | **1236** | 500 | **1251** | **1142** |
| 192 | Array | 902 | 181 | 895 | 780 |

Each trace compiled five app packages and no views. At 192 resources generation took 29 ms on both untraced saves. Comparing the route lists and registration order accounted for 290 and 434 method and path pairs respectively. The 192 creation tests and a regional headline check passed on the original router. Go reported 55 seconds in the shared controller test package alone. That covers the tests, including setup. It cannot tell us how much went to migrations.

**Repeat with an app anyone can build.** [Change just the publishing desk’s explanation](REFERENCE.md#explain-a-rejected-story-on-one-desk) of a missing body. Each run starts a fresh journal with the same 192 scaffolds. Both the original and new form return 422. Check the message and the saved stories on both desks.

| Tool | Save to HTTP | Generation | Go build | Root compile in a separate build |
| --- | ---: | ---: | ---: | ---: |
| Previous | **1197** | 29 | **1099** | 511 |
| Ordered registrations | 891 | 29 | 779 | 169 |

The first run used the new exercise on the previous generator. Both passed all 192 creation tests. The second run timed that final command separately at 55.625 seconds including its build. The profiled builds ran separately from the HTTP timings. One observation per tool.

A second maintainer ran the exercise from clean sources with all three check files on both tools. The previous save missed again at 1,219 ms, with 1,116 ms in Go. The new response took 899 ms with 776 ms in Go. Generation took 29 ms in each. Both passed 192 creation tests in separate commands taking 61.054 and 57.937 seconds including their builds. Each save changed one of 2,278 files.

**Cost at startup.** On one copy of the 192-resource journal, regenerate first with the previous tool and then with the new one. In `testing.B.Loop` assign `router.New(nil)` to a package variable. Three 500 ms runs per tool with `-benchmem`. The median time to create a router was 814 µs before and 823 µs after. Allocations went from 5,913 to 5,914 per router. No requests ran. This small sample cannot establish a change in request latency.

### Changing the model in the same journal

[Run the original model check](REFERENCE.md#change-a-date-and-a-validation-rule). All 228 creation tests passed. The date and validation saves took 562 and 602 ms at four resources and 898 and 934 at 32. They missed at 64 (1,349 and 1,636 ms) and 128 (2,331 and 2,470 ms). At 128, Go builds alone took 2,234 and 2,381 ms. Generation took 19 ms each time.

On the 128-resource journal with a regional reader the same edits took 2,321 and 2,387 ms under trace. We tried the [private model move](DECISIONS.md#editing-a-model-across-desks) with four publishing models and a separate regional controller. Four views compiled. Each pair below gives the date and validation saves on one warmed copy. Repeat without tracing on a fresh copy.

| Root registration | Traced | Without trace | Root compile on traced validation |
| --- | ---: | ---: | ---: |
| Calls into an extra package | 689 / 997 | 683 / 984 | 244 |
| Adjacent calls grouped in that package | 702 / 782 | 683 / 811 | 30 |
| Array with that package | 683 / 802 | 688 / 766 | 35 |
| Array with the ordinary file locations | 690 / 886 | 688 / 876 | 127 |

The last arrangement needed one less generated package. These observations do not establish a ranking. The private generator recognized fixed names. The supported app still has a single model package and the model test still fails at the larger sizes.

## Preparing a journal database

Compare [the previous version](https://github.com/tramhq/tram/commit/c9ee1f669b54e2410c3e241241f2a344a0729692) with [one run of the new migration checks](DECISIONS.md#d212-prepare-a-fresh-database-for-each-test). Linux, warm builds, SQLite in memory. Measure [a save](#changing-one-form-in-a-large-journal) separately.

| In the same 192-resource journal | Before | After |
| --- | ---: | ---: |
| Prepare one app with `apptest.New(t)` | 509 ms | 130 ms |
| Read column descriptions during setup | 97,248 rows | 1,008 rows |
| Run `go test -count=1 -run '^TestCreatePost$' ./app/controllers` | 1.205 s | 0.824 s |
| Run all 192 creation tests with `-run '^TestCreate'` | 53.672 s | 6.864 s |

**One test.** Take the median of five setups after a warm-up. Setup includes router construction. Posting the form, reading back the story, checking the redirect and opening the page together took under 1 ms after setup in each warm run. A separate trace counted 192 migration callbacks and 192 queries for column descriptions on each build. The new code also read the schema version 383 times. The last two rows are one timed command each, including builds. The tests can run in parallel.

**What grows?** Keep the same router and run just that post test after the first 4, 48 or 96 migrations on the earlier version. SQLite setup took 2.8, 46 and 146 ms. On local PostgreSQL 18.7 the first two sizes took 31 and 249 ms, medians of three after warm-up. We left PostgreSQL unchanged.

**Repeat on a simpler schema.** [Run both database benchmarks](REFERENCE.md#time-a-fresh-sqlite-test-database). On the same host, time a fresh database with one table per migration and another with one large batch after an initial `stories` table. Use the same benchmark functions on all three builds. Three runs of three iterations, median milliseconds per database.

| History | Tables added | Before | Read each changed table | One table or full catalog |
| --- | ---: | ---: | ---: | ---: |
| One per migration | 4 | 1.19 | 1.24 | 1.13 |
| | 48 | 33.50 | 13.98 | 13.84 |
| | 192 | 401.73 | 99.39 | 98.62 |
| In one batch | 4 | 0.77 | 0.91 | 0.81 |
| | 48 | 3.74 | 6.22 | 3.91 |
| | 192 | 15.12 | 27.96 | 15.25 |

The middle build regressed on batches. [An independent run](DECISIONS.md#d212-prepare-a-fresh-database-for-each-test) first exposed it. The last build reads the entire catalog when several tables gain columns. With one table per version at 192, total allocations went from 54.4 to 18.8 MB per database. We still [check names and selectors](internal/schema/names.go) across earlier tables after each change.

## Adding a calendar to the journal

December 15, 2026. Linux on WSL2, Go 1.27.5, cgo off, SQLite. Run [modelgrowth](REFERENCE.md#change-a-date-and-a-validation-rule) and [deskmodel](REFERENCE.md#make-the-same-edits-in-a-separate-package) separately. Each pair shows a date edit then a validation edit in milliseconds from save to the changed HTTP response. Each column used one warm session per size and checked all 228 creation tests.

| Resources | Shared models | First `publishing.Post` trial | After correcting the [watcher](DECISIONS.md#d224-add-a-calendar-without-moving-the-news) |
| ---: | ---: | ---: | ---: |
| 4 | 538 / 609 | 558 / 631 | 549 / 628 |
| 32 | 904 / 952 | 595 / 695 | 594 / 672 |
| 64 | **1350 / 1380** | 620 / 754 | 625 / 740 |
| 128 | **2325 / 2364** | 717 / 884 | 675 / 885 |

**Independent run after [checking module boundaries](DECISIONS.md#d224-add-a-calendar-without-moving-the-news).** The same two edits to the separate package took 564 / 616, 594 / 669, 622 / 747 and 673 / 863 ms at 4, 32, 64 and 128 resources. All 228 creation tests passed.

The shared model check failed on four saves. Generation took 10 and 10 ms at 64, 19 and 20 ms at 128. The Go build alone took 1304 and 1333 ms, then 2246 and 2288 ms. The first two columns used the initial implementation. The last repeats the new layout after fixing the cache for named model imports. In this check no other desk reads a publishing model.

**Add two resources to the 128.** In a separate trial we [scaffolded events and reservations](REFERENCE.md#start-a-calendar-beside-the-news). The four saves changed the event’s date display, changed the invalid date rule, edited a comment on a public method and changed a story. Each row used a fresh set of edits. We checked the HTTP result, including a rejected date without a new row. For a comment we waited for the server switch and checked that behavior stayed the same.

| Layout | Date | Rule | Comment | News |
| --- | ---: | ---: | ---: | ---: |
| Shared models | **2330** | **2421** | **2377** | **2355** |
| Separate controllers and date helper | **1098** | **2191** | **2109** | **2192** |
| Also use a stable database adapter | 538 | **2277** | **2212** | **2192** |
| Fixed destination prototype | 678 | 832 | 819 | **2170** |
| Fix the blank date message, trace off | 665 | 862 | 823 | **2144** |
| Show latest event on one story | 881 | **1065** | **1083** | **2211** |
| Same link, trace off | 867 | **1076** | **1061** | **2182** |
| Move just that reader to its own controller package | 705 | 876 | 828 | **2202** |
| Real scaffold with that link, shared news controllers | 891 | **1084** | **1067** | **2214** |
| Same link, trace off | 879 | **1093** | **1116** | **2197** |
| Same link after the watcher fix | 871 | **1094** | **1076** | **2133** |
| After the fix, trace off | 863 | **1076** | **1031** | **2173** |

The first four trials reported an invalid date before a missing date. The later trials check missing input first. Traces showed all 128 news views recompiling on all three calendar changes in the shared model. Both helper trials spared those views only for the date. Moving the types spared all 128. Calling `calendar.Events().Last(ctx)` from `PostsController.Show` and passing the event to the story view brought back one view and the shared controllers. After fixing the watcher, generation on each warm save took 19 ms instead of 51–52 ms. The rule still spent 1000 ms in `go build`. Moving the reader was a private experiment on the fixed destination prototype.

**Change only the address of the news.** On the three-resource app we changed `/posts` to `/stories`. A build without [the restore check](DECISIONS.md#d224-add-a-calendar-without-moving-the-news) recompiled ten app subpackages and allowed a stale importer to write. The check added one compile of the calendar models, 26 ms of compiler work. A [type alias](DECISIONS.md#d142-keep-the-router-when-only-a-controller-body-changes) kept that compile and added another 5 ms. The build trace measures compiler work. It cannot tell us the extra time a reader waits.
