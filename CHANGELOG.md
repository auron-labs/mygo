# Changelog

## [0.12.0](https://github.com/auron-labs/mygo/compare/v0.11.1...v0.12.0) (2026-12-06)


### Features

* add foreground process detection in terminal ([b418195](https://github.com/auron-labs/mygo/commit/b418195c363409556df4f9b0fc7a829ba1431eaf))
* **cli:** run the CLI as a Go tool in the web template ([cb485fd](https://github.com/auron-labs/mygo/commit/cb485fd9f7ed6581005e2d703d6cb390fd0a7f0e))
* **cmd/mygo:** add windows.packageIdentity and NSIS customUnInstallBefore hook ([d009919](https://github.com/auron-labs/mygo/commit/d009919a5ee59e21fb7c66bf9ce4f28d27702374))
* **deps:** upgrade MyGo to 0.11.1 ([a851928](https://github.com/auron-labs/mygo/commit/a851928fb66129d0960fb6a1971b27bea6ac5232))
* **editor:** add FindQuery and SetFindQuery on State and DiffState ([b5cf8d0](https://github.com/auron-labs/mygo/commit/b5cf8d0c3ac88ab51be6280f27884cd772df77fb))
* **editor:** add MultiCursorModifier and State.OffsetAt ([d8e6867](https://github.com/auron-labs/mygo/commit/d8e6867181911cafe354434444ec22137100dfcf))
* **editor:** add State.ScrollX and State.SetScrollX ([2194a09](https://github.com/auron-labs/mygo/commit/2194a0937b09689e325d97106c11e92548fba6ba))
* **generator:** report panics from bound methods ([01d91a4](https://github.com/auron-labs/mygo/commit/01d91a4b233f271e407f2578a46f71efdf46b3bc))
* improve multi-cursor dragging ([b979503](https://github.com/auron-labs/mygo/commit/b9795036dd17f18b11214c26f98ae41a4cceb74f))
* keep MyGo's crash log in the support bundle ([f41024c](https://github.com/auron-labs/mygo/commit/f41024c4b08f220c35a6746b70a4dca950ba4f9a))
* **notifications:** add read-only NotificationSendersSupported() ([f87812d](https://github.com/auron-labs/mygo/commit/f87812d7f5e7d66e17b89403d6705b1855fefa2f))
* **plain:** support summonable panel windows ([f3d10e0](https://github.com/auron-labs/mygo/commit/f3d10e0e3eb4c0c01723dbddd29335bf1b7ecd6b))
* **ui:** hide the bar of tabs on a router's page ([fdfd57a](https://github.com/auron-labs/mygo/commit/fdfd57a1ca7f869a03e693379bd53ec986afa2c1))
* **webview:** close views owned by ui.Local ([04262fe](https://github.com/auron-labs/mygo/commit/04262fedbd4655326e83c19775551205e81eb6dc))
* **window:** add WindowOptions.DisableFocus ([fc725f4](https://github.com/auron-labs/mygo/commit/fc725f4ce587c3bb6758391ff395597216a8caa6))


### Bug Fixes

* **audio:** skip FLAC metadata bodies on open ([b5ec28c](https://github.com/auron-labs/mygo/commit/b5ec28c8307dd307379ea318ffe1a138ee3c1a5f))
* **cli:** find exports of packages built for a main package's profile in mygo vet ([72f4ad0](https://github.com/auron-labs/mygo/commit/72f4ad0e5dbcc543f38ad5acabd860dc001e7fec))
* **d3d11:** draw on the GPU of the primary display unless the user chose one ([cd3a540](https://github.com/auron-labs/mygo/commit/cd3a54005ffa5df542da18736229403ed1d8a6e4))
* **editor:** keep closing brackets inside line comments on Enter ([419bcf4](https://github.com/auron-labs/mygo/commit/419bcf4fc30a265650563567f685f914a7300b78))
* **editor:** keep trailing line comments commented on Enter ([9841996](https://github.com/auron-labs/mygo/commit/984199666879960d0ff371d09782cb3b39bc7a4c))
* **examples:** preserve timeline scrubber while dragging ([07fb15a](https://github.com/auron-labs/mygo/commit/07fb15a2bed6575414365745bceb39fa6e8ca258))
* **framework:** find the enclosing module for apps inside a larger one ([ec288b3](https://github.com/auron-labs/mygo/commit/ec288b3bfca5d2bcba9fd8712242d70cc63ab94a))
* **generator:** keep page zoom on Windows under MyGo 0.11 ([c2d111a](https://github.com/auron-labs/mygo/commit/c2d111a8ed0b582d9333dd22a8a39be047fcd749))
* **gl:** fit the shader's inputs in OpenGL ES 3.0's 60 components ([1f86afd](https://github.com/auron-labs/mygo/commit/1f86afd055182247db20b915b3f2e6a32199b1d6))
* **mac:** sign the code in Contents/Frameworks from the inside out ([e43ca3a](https://github.com/auron-labs/mygo/commit/e43ca3ab973a60226ce8f48dbb0bc4950cc506dc))
* **mygomcp:** name the form role MyGo 0.11 adds ([aeff6cd](https://github.com/auron-labs/mygo/commit/aeff6cd83954677d385940032d53d70f565001c5))
* **transfer:** support non-PNG image drops across platforms and harden file URL parsing ([8a9fd71](https://github.com/auron-labs/mygo/commit/8a9fd71bc8f1063e0275ca35951daa715cb11eae))
* **ui:** edit a TimeInput on phones: digits from the on-screen keyboard, a tap switches AM/PM ([c1a12bf](https://github.com/auron-labs/mygo/commit/c1a12bfbed8e174cd29af938e3b0669b36de0eba))
* **ui:** keep a selection drawn under the menu opened on it ([24e63ec](https://github.com/auron-labs/mygo/commit/24e63ec7f613592be3c5358fb1bd02a57e91e853))
* **ui:** keep the children of an element going with an Exit in its copy ([f45229a](https://github.com/auron-labs/mygo/commit/f45229a9711dfa03015187d7e25ccb38e788b40b))
* **ui:** rasterize text a transform scales without hinting, so it grows with the scale on Linux ([05489ba](https://github.com/auron-labs/mygo/commit/05489ba6a44f370962d424414dfd3fa30288df44))
* **ui:** show a Windows window before the GPU's device is made ([dd6bdef](https://github.com/auron-labs/mygo/commit/dd6bdefeb30a5cca308cb136e0e6c4d1b84ba564))
* **ui:** tell the surface that the window takes back after a dialog closes ([ab0f438](https://github.com/auron-labs/mygo/commit/ab0f4389bd5b58fef5ed7a47591450eafd990a24))
* **website:** keep workers.dev preview URLs on with custom domains ([3a40b6e](https://github.com/auron-labs/mygo/commit/3a40b6e1d611803934cbc27b7eb10b3c04179c9b))


### Performance Improvements

* **markdown:** avoid splitting table rows twice ([42823a6](https://github.com/auron-labs/mygo/commit/42823a66a72b2a5c8f633ce6ef25528e5a316d9f))
* reduce background and idle power usage across tray, input regions, dispatch, and Metal trim ([d1424cb](https://github.com/auron-labs/mygo/commit/d1424cb2d45b771dc83863095609b1924839ef45))
* **ui:** build the flex item where it lies ([3baba39](https://github.com/auron-labs/mygo/commit/3baba39398464fdabc4aeb409532591483810ed7))
* **ui:** measure short definite-height rows directly ([3c0723c](https://github.com/auron-labs/mygo/commit/3c0723c6680106a6ecaaa1bd5d757fa70f44dca3))
* **ui:** stream-decode PNGs row-by-row in DecodeBitmapScaled ([e66259e](https://github.com/auron-labs/mygo/commit/e66259ee4eb20a5b3cec94ba22476a62fd616632))
* **ui:** sum a flex line's main size along the walks that resolve it ([25918a1](https://github.com/auron-labs/mygo/commit/25918a1dd18593aeb76c8442f3b0a06c1fed6dbd))
* **ui:** walk the flex items of a line fewer times ([f7fdefd](https://github.com/auron-labs/mygo/commit/f7fdefdf32c83f1a670fc59fed95837ac8eb6f91))
