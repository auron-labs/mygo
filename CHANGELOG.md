# Changelog

## [0.13.0](https://github.com/auron-labs/mygo/compare/v0.12.0...v0.13.0) (2026-12-08)


### ⚠ BREAKING CHANGES

* **ui:** the retained ui engine of 1.0

### Features

* give access to terminal process args ([6b399d0](https://github.com/auron-labs/mygo/commit/6b399d061b22d8072d52788048ecb0098fc28f33))
* **richtext:** draw tasks done as outlined boxes with CheckboxOutline ([c55743f](https://github.com/auron-labs/mygo/commit/c55743ff33c400bd28000ffe998c30f6d5f4a3dc))
* **ui:** add opt-in BreakAll grapheme wrapping for Text and RichText ([#2815](https://github.com/auron-labs/mygo/issues/2815)) ([f3832ba](https://github.com/auron-labs/mygo/commit/f3832ba0673366b0fdcb1abac0d446320cd5cb13))
* **ui:** the retained ui engine of 1.0 ([70d9fd8](https://github.com/auron-labs/mygo/commit/70d9fd88c6e82b04a91e091bdb2421b259659cf9))


### Bug Fixes

* **android:** answer ENOSYS to the pidfd calls seccomp forbids before Android 12 ([#3006](https://github.com/auron-labs/mygo/issues/3006)) ([06f86d2](https://github.com/auron-labs/mygo/commit/06f86d2a7873f2021248f03869e88db4bb0265c7))
* **android:** keep fonts registered in init until the host is there ([#3024](https://github.com/auron-labs/mygo/issues/3024)) ([c1f06e6](https://github.com/auron-labs/mygo/commit/c1f06e600efe984dca9eb79aeea755629b4024e0))
* **android:** pass GL's float arguments as integers on 32-bit ARM ([#3007](https://github.com/auron-labs/mygo/issues/3007)) ([5a5f496](https://github.com/auron-labs/mygo/commit/5a5f4964aa85690b94a68176b6788579427be0fc))
* **android:** start each launch following the system's appearance ([#2361](https://github.com/auron-labs/mygo/issues/2361)) ([4e76628](https://github.com/auron-labs/mygo/commit/4e76628db644f9c230177d261398b686ffbcc0ee))
* **documents:** save and revert where a rename moved the file ([#2322](https://github.com/auron-labs/mygo/issues/2322)) ([c94abd3](https://github.com/auron-labs/mygo/commit/c94abd338ec216ff32a13183102f49af26fae310))
* **gl:** leave drivers room in OpenGL ES 3.0's 60 varying components ([#3062](https://github.com/auron-labs/mygo/issues/3062)) ([522031c](https://github.com/auron-labs/mygo/commit/522031c050e29bcb710c24b2dfdf63c8e152a0b5))
* **linux:** guard empty asked slice in laidOut and reset in willShow ([#3053](https://github.com/auron-labs/mygo/issues/3053)) ([1bd6869](https://github.com/auron-labs/mygo/commit/1bd68699224c3e8a29ef59c8785a347bae0bd0dd))
* **linux:** restore minimize and maximize where the settings portal names no button layout ([#3032](https://github.com/auron-labs/mygo/issues/3032)) ([0abb84e](https://github.com/auron-labs/mygo/commit/0abb84e20f2449e9b53b1871941068c3f81be413))
* **linux:** set JSC_SIGNAL_FOR_GC=34 when signal 34 is free ([#2999](https://github.com/auron-labs/mygo/issues/2999)) ([bdddfb2](https://github.com/auron-labs/mygo/commit/bdddfb2b9e5a5e7ba166f40796e6d9129eafd1bf))
* **linux:** take 1.0's clipboard, hotkey and drop imports ([1bf7312](https://github.com/auron-labs/mygo/commit/1bf73120f72db91f6e9bc2659a2dc45d034db8cc))
* **linux:** use JSConfigureSignalForGC instead of JSC_SIGNAL_FOR_GC ([#3009](https://github.com/auron-labs/mygo/issues/3009)) ([a75bad2](https://github.com/auron-labs/mygo/commit/a75bad270341e08c05a428fa1a7d4164e7a571bc))
* **markdown:** resolve anchors of duplicate headings as GitHub does ([#2749](https://github.com/auron-labs/mygo/issues/2749)) ([9df0040](https://github.com/auron-labs/mygo/commit/9df00404b16b43873dd2836db68a50bd74bd2888))
* **markdown:** round code spans' grounds and measure table cells as drawn ([#2977](https://github.com/auron-labs/mygo/issues/2977)) ([329607d](https://github.com/auron-labs/mygo/commit/329607d65973dfd3dfb46033f3e13aaf866ddc10))
* match the fork's module path in the CLI version patterns ([67e7279](https://github.com/auron-labs/mygo/commit/67e72793a962ec545984273d83122f91192f70ac))
* **mobile:** a sheet or drawer pulled past where it rests leaves no gap ([#3060](https://github.com/auron-labs/mygo/issues/3060)) ([a890385](https://github.com/auron-labs/mygo/commit/a890385d5ac330a4f009dd920395ff9faac7beef))
* **netimage:** keep a picture's caching headers when a 304 leaves them out ([#2310](https://github.com/auron-labs/mygo/issues/2310)) ([76874fb](https://github.com/auron-labs/mygo/commit/76874fb0b7241f0ebbb8c36e3a921592defff8e6))
* **onevra:** keep collapsed breadcrumbs laid out ([ce633c1](https://github.com/auron-labs/mygo/commit/ce633c1897c47dde5fc58054a4abc4a7f75ad271))
* **ui/mobile:** name a picker's wheels in the app's language ([#3022](https://github.com/auron-labs/mygo/issues/3022)) ([e0f8dc3](https://github.com/auron-labs/mygo/commit/e0f8dc3bce0abf576f5c65a72ce943456bdaa01a))
* **ui:** a capture paints again when the last frame drew masks for itself alone ([ff9e97a](https://github.com/auron-labs/mygo/commit/ff9e97ae4919e62e8368140bccdabd385c262e1c))
* **ui:** a Position transition on a curve turned on its way goes on from where it shows ([#3059](https://github.com/auron-labs/mygo/issues/3059)) ([d6ff574](https://github.com/auron-labs/mygo/commit/d6ff574acdb48bbf10413bf868be97ef730ed2a9))
* **ui:** an element's Size, Truncated, InView and Transitioning watch it once, read in a binding too ([#3037](https://github.com/auron-labs/mygo/issues/3037)) ([fca5ad9](https://github.com/auron-labs/mygo/commit/fca5ad9b79202da81b5557620e31f1f2ed15d2cd))
* **ui:** an input the app labels as its placeholder reads keeps its label, in Texts too ([#3035](https://github.com/auron-labs/mygo/issues/3035)) ([99a5bd9](https://github.com/auron-labs/mygo/commit/99a5bd990c8dc88508279b18a2fb1866f5df5f7e))
* **ui:** don't hold input to a drawing's low frame rate ([#3018](https://github.com/auron-labs/mygo/issues/3018)) ([34382a7](https://github.com/auron-labs/mygo/commit/34382a7da92bf960f23e95fc79121dc59b0fa162))
* **ui:** forget the remembered column when assistive technology selects text ([#2213](https://github.com/auron-labs/mygo/issues/2213)) ([a69cd90](https://github.com/auron-labs/mygo/commit/a69cd9047540cd6ff9982e6fbb4379d1b395d68e))
* **ui:** keep a drawn menu's muted text muted on a pale highlight ([#2996](https://github.com/auron-labs/mygo/issues/2996)) ([7c272f9](https://github.com/auron-labs/mygo/commit/7c272f9dfe4cd152c471e9546d78911d5f732b76))
* **ui:** measure a row that scrolls sideways at the width it lays out at ([#2998](https://github.com/auron-labs/mygo/issues/2998)) ([112856e](https://github.com/auron-labs/mygo/commit/112856ece4bfe5e585d1740c420b786adbe8e972))
* **ui:** migrate-ui on element params, Size, InsetShadow, Track; report window-value reads in bodies ([#3017](https://github.com/auron-labs/mygo/issues/3017)) ([9aa5fb1](https://github.com/auron-labs/mygo/commit/9aa5fb169b231dc1fc44df41ecdac685de62188d))
* **uimigrate:** a field of a file that does not import ui is not taken for an element's ([#3068](https://github.com/auron-labs/mygo/issues/3068)) ([d361762](https://github.com/auron-labs/mygo/commit/d36176282601f24b5141ccba1dee66fb40aad1b4))
* **uimigrate:** drop the context at every call of a function that lost it ([#3065](https://github.com/auron-labs/mygo/issues/3065)) ([2b77c7f](https://github.com/auron-labs/mygo/commit/2b77c7ff4e20b223e69832c0fdf42738662b37a0))
* **uimigrate:** handle Size(w,h), defer/go calls, callback types, Draw callbacks, color locals, Menu.Chosen, and style hints ([#3013](https://github.com/auron-labs/mygo/issues/3013)) ([895b762](https://github.com/auron-labs/mygo/commit/895b762bd37d93a0ff9085a65748cc0af8d4331c))
* **uimigrate:** leave 1.0 code's ScrollState, shaping and other types' With alone ([#3025](https://github.com/auron-labs/mygo/issues/3025)) ([a9a9e97](https://github.com/auron-labs/mygo/commit/a9a9e972801e6ada719489455cd7e907e4f1dc2f))
* **uimigrate:** leave no ScrollState TODO in a file that makes it with NewScrollState ([#3066](https://github.com/auron-labs/mygo/issues/3066)) ([ce30bf7](https://github.com/auron-labs/mygo/commit/ce30bf794d9e5289d0722540936d414d70874120))
* **uimigrate:** no TODO on 1.0's pointer arguments and readers kept in variables ([#3058](https://github.com/auron-labs/mygo/issues/3058)) ([2fea897](https://github.com/auron-labs/mygo/commit/2fea897eb8417f41908ed4a24175c66e085786aa))
* **ui:** NewTesterWith keeps Preferences.ReduceMotion ([#3036](https://github.com/auron-labs/mygo/issues/3036)) ([10458be](https://github.com/auron-labs/mygo/commit/10458be0835a9cffce76e5a5d89e2aa5abccdcf8))
* **ui:** stop bindings of removed elements; dispose editor parts' bindings with them ([#3055](https://github.com/auron-labs/mygo/issues/3055)) ([62bb2e1](https://github.com/auron-labs/mygo/commit/62bb2e1b36ca35ab0cecea59cabb2d954fdd995f))
* **ui:** Tester.KeyRepeat sends a key's auto-repeat, for apps' tests of ShortcutRepeated ([#3030](https://github.com/auron-labs/mygo/issues/3030)) ([1417eb9](https://github.com/auron-labs/mygo/commit/1417eb9e4ad86df7b9e4c28a346fa86fa3f95cb4))
* **uivet:** no report on ui.Animated's writes, nor on a view given to a window or tester of its own ([#3063](https://github.com/auron-labs/mygo/issues/3063)) ([43de721](https://github.com/auron-labs/mygo/commit/43de72148b7784a06bbca7bf5802c914f0a081e5))
* **vulkan:** the first frame waits for no opaque general pipeline, and the heap is given back after the pipelines ([#3064](https://github.com/auron-labs/mygo/issues/3064)) ([d5a9361](https://github.com/auron-labs/mygo/commit/d5a9361ddb160b3ac4ad909e8cfd4e37ed8738bc))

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
