# Changelog

## [0.16.0](https://github.com/auron-labs/mygo/compare/v0.15.0...v0.16.0) (2026-12-13)


### Features

* **audio/aac:** use native AudioToolbox and Media Foundation decoders on macOS and Windows ([#2759](https://github.com/auron-labs/mygo/issues/2759)) ([b5ab508](https://github.com/auron-labs/mygo/commit/b5ab5085553a39c9917c13e543367ae8b17a3f53))
* **audio/aiff:** add pure-Go uncompressed AIFF/AIFC decoder ([#2735](https://github.com/auron-labs/mygo/issues/2735)) ([6f051df](https://github.com/auron-labs/mygo/commit/6f051df77e02c90caa1c888098a159364dde9486))
* **cli:** add JSON output for mygo doctor ([#2658](https://github.com/auron-labs/mygo/issues/2658)) ([480c8a6](https://github.com/auron-labs/mygo/commit/480c8a65f3b50b4d3d6ad12738d895b24a03e44b))
* **cmd/mygo:** put Android apps on Android TV's launcher with android.tvBanner ([#2985](https://github.com/auron-labs/mygo/issues/2985)) ([7f97985](https://github.com/auron-labs/mygo/commit/7f979857442c84bdac7fd26bcc68ea3b2c2d4406))
* **editor:** add gutter geometry and styling ([cb07eac](https://github.com/auron-labs/mygo/commit/cb07eac31384d21feb197faa5fc1e63000663809))
* **editor:** DiffState.ScrollX and MaxScrollX ([585f13d](https://github.com/auron-labs/mygo/commit/585f13d211ea4a1410b248d70f41f063f60e10cf))
* **framework:** harden logging and error telemetry ([1ccd3b2](https://github.com/auron-labs/mygo/commit/1ccd3b232103b35819fbc41269ee72e0d1d0c16d))
* **framework:** harden logging and error telemetry ([7e7ae98](https://github.com/auron-labs/mygo/commit/7e7ae98dd7c97cd0c7ccb1d4c59890038c24b543))
* **mobile:** support Android share intents and mobile file associations ([0fd98b9](https://github.com/auron-labs/mygo/commit/0fd98b905131ec1afb120e6523b048429da51a6d))
* **netproxy:** expose the system proxy lookup ([#2877](https://github.com/auron-labs/mygo/issues/2877)) ([e08e761](https://github.com/auron-labs/mygo/commit/e08e7617382196f63ea709801870526fd6d16146))
* **plugins/audiocapture:** microphone and system audio capture ([#3320](https://github.com/auron-labs/mygo/issues/3320)) ([0210041](https://github.com/auron-labs/mygo/commit/02100418c7805fa63fe1b34806ff323f32ee3659))
* **ui:** move the focus by where elements are, for TV remotes ([fcfcea3](https://github.com/auron-labs/mygo/commit/fcfcea3b505dc8e36c1bd3cc5458fd03725a76a7))
* **ui:** run a function once the frame showing a change is presented ([854b359](https://github.com/auron-labs/mygo/commit/854b3597392a09100984dc5fc06e028a08dc3734))


### Bug Fixes

* **audio/mp3:** switch decoder backend to tphakala/go-mp3 ([42512c2](https://github.com/auron-labs/mygo/commit/42512c2b6940beabc882a25260b110084cfcb9ca))
* **audiocapture:** report no speech once a recording ends ([cecee0f](https://github.com/auron-labs/mygo/commit/cecee0f4c1868979089774d617f5a98225456d39))
* **audio:** smooth discontinuities on Player.Seek with a short de-click ramp ([46e8757](https://github.com/auron-labs/mygo/commit/46e875725aaf336cecc145affc74ebc7e5bcd128))
* **darwin:** enter full screen once the window shows ([#2649](https://github.com/auron-labs/mygo/issues/2649)) ([d0536d9](https://github.com/auron-labs/mygo/commit/d0536d950bf7f618ef5492b8a51f36ef83e87899))
* **darwin:** honor the quit Apple Event’s reason when the session ends ([6449165](https://github.com/auron-labs/mygo/commit/64491653d2e912c2fd2968f15ecd17a8de27114c))
* **dev:** stop the running build when a changed resource it holds cannot be replaced ([#3365](https://github.com/auron-labs/mygo/issues/3365)) ([7b12bd6](https://github.com/auron-labs/mygo/commit/7b12bd6eaac9e4cefbc1444e2a777eba189ca46e))
* **dialog:** a macOS save panel keeps its default name's extension once ([3e43690](https://github.com/auron-labs/mygo/commit/3e43690c4f6ef1b54a4919a0f9510bcb638489f1))
* **documents:** Rename to the same name in other case changes its case ([4fefb8c](https://github.com/auron-labs/mygo/commit/4fefb8cf2875eb0df74ab47689d01922053596e4))
* **editor:** keep the middle drag from pasting the PRIMARY selection ([7de5c81](https://github.com/auron-labs/mygo/commit/7de5c811d6aa3b2ab42338078421c542d0b282c7))
* **editor:** paste the PRIMARY selection on a middle click that does not drag ([7262259](https://github.com/auron-labs/mygo/commit/7262259188c86799e8e182e364eae0eb52ec0669))
* **editor:** split diff divider and empty-side lines ([#3357](https://github.com/auron-labs/mygo/issues/3357)) ([59a4e70](https://github.com/auron-labs/mygo/commit/59a4e7020ec5c94f4ef19d77e8c0df2d770e96a2))
* **editor:** tell assistive technology where the lines of a moved editor show ([b483a68](https://github.com/auron-labs/mygo/commit/b483a68543b9aa29fe95cd8cb1d239536feb09fc))
* **glass:** compile the group shader on first use, not at package init ([#3348](https://github.com/auron-labs/mygo/issues/3348)) ([bb22661](https://github.com/auron-labs/mygo/commit/bb22661c662f23d0cc948295414163e7ca3b8404))
* **gpu:** cut a clip scaled with its element as a rectangle of the frame ([#3352](https://github.com/auron-labs/mygo/issues/3352)) ([9979bc2](https://github.com/auron-labs/mygo/commit/9979bc2137447fd277c37acf96c5504f3ed3d707))
* **linux:** take file drops Hyprland offers to move only ([f3f03bb](https://github.com/auron-labs/mygo/commit/f3f03bb2ee5e020b6cde2fffa500b5c9b08386b8))
* **linux:** tell pages of dropped files WebKitGTK hides ([b173f9d](https://github.com/auron-labs/mygo/commit/b173f9de048569e7f88052046442894967f6844e))
* **syntax:** lex Rust lifetimes and labels without opening strings ([#3423](https://github.com/auron-labs/mygo/issues/3423)) ([aadec7b](https://github.com/auron-labs/mygo/commit/aadec7b56d41860c4809b2aec0ec8a5e5706dfeb))
* **terminal:** refresh hovered links when their target changes in place ([d0fa384](https://github.com/auron-labs/mygo/commit/d0fa384a1fb663e14b9879220045807df9297845))
* **terminal:** restore modes when a Conn shell regains control ([#2912](https://github.com/auron-labs/mygo/issues/2912)) ([2f2d02f](https://github.com/auron-labs/mygo/commit/2f2d02f81aef4abba15c263330ae59b2164d8ac5))
* **text:** inherit last text span style instead of inline object span when ellipsizing ([9eb8e5c](https://github.com/auron-labs/mygo/commit/9eb8e5c21f245ba2b6f6904fd779d925fb99f8d4))
* **text:** keep the caret geometry of shared layouts safe across goroutines ([48a0e19](https://github.com/auron-labs/mygo/commit/48a0e193a79b6632ca6dde93517fb93c4299b5b0))
* **ui/command:** palette rows follow the theme, read tracked ([#3431](https://github.com/auron-labs/mygo/issues/3431)) ([608a4f9](https://github.com/auron-labs/mygo/commit/608a4f958be57eefe5929f351492aab3e33648ae))
* **ui:** a menu whose build holds on an async value shows nothing instead of panicking ([eae18a9](https://github.com/auron-labs/mygo/commit/eae18a9bc48fdda4bf8acaeb55612d0ce847ec08))
* **ui:** a RichText keeps its link's focus as it makes its runs again ([d4716ab](https://github.com/auron-labs/mygo/commit/d4716ab15eb81df14055c604ff7950b301bd2c56))
* **ui:** an Escape that nothing takes leaves the focus where it is ([8b48db8](https://github.com/auron-labs/mygo/commit/8b48db844d9c3c156d805009fa237c6589b1235c))
* **ui:** cut access bounds to what a collapse or a ClipInset shows ([dd955b7](https://github.com/auron-labs/mygo/commit/dd955b7e8c46d4c726c3e1fd52739119ace45dc9))
* **ui:** keep a posed rich text’s links and caret in layout space ([#3334](https://github.com/auron-labs/mygo/issues/3334)) ([7d7e64a](https://github.com/auron-labs/mygo/commit/7d7e64a0eb8d34f98c95f102f8570bda5ab33000))
* **ui:** keep the choice of a read-only Combobox ([19ed1d9](https://github.com/auron-labs/mygo/commit/19ed1d93ff71011934961cf0dccc93dc6e361481))
* **uimigrate:** migrate style chains on terminal.View ([ebd9c18](https://github.com/auron-labs/mygo/commit/ebd9c18b2115410d53bc26e3a7d119af37d76f11))
* **ui:** remove discarded canvases when group opacity takes ops back ([#3358](https://github.com/auron-labs/mygo/issues/3358)) ([0ab9593](https://github.com/auron-labs/mygo/commit/0ab95932d03da8497dfe7358911e70545e000e9b))
* **ui:** Tab enters a focus group at its first, not at a toggle that is on ([6f68b01](https://github.com/auron-labs/mygo/commit/6f68b01fd3be5070df9eeb07e3b2117ead07ea74))
* **ui:** Tab reaches a popover anchored on a link of a RichText ([7424266](https://github.com/auron-labs/mygo/commit/74242664561d5b15c3153b5b3621cb59aaa23c34))
* **ui:** tell OnSlowFrame of a frame whose OnFrame functions took long ([ebd592b](https://github.com/auron-labs/mygo/commit/ebd592bd9a5cfe57d6960c813ce74beabcfcdf9b))
* **ui:** tell the platform the text input's state once it changes ([#3337](https://github.com/auron-labs/mygo/issues/3337)) ([3808a7e](https://github.com/auron-labs/mygo/commit/3808a7e39ed69a8fb7a8e41ca0e719008d9b2441))
* **windows:** smooth DirectWrite text scaling during animation ([13edb36](https://github.com/auron-labs/mygo/commit/13edb3670fdc8ec38003431fd0a921ee213a2a7a))


### Performance Improvements

* **audio/flac:** use SEEKTABLE metadata to narrow seeks ([#2738](https://github.com/auron-labs/mygo/issues/2738)) ([e7effef](https://github.com/auron-labs/mygo/commit/e7effef7aacfc8d4d6d667c45bf23c15202a9983))
* **gpu:** reuse masks for moving linear gradient clips ([35fe858](https://github.com/auron-labs/mygo/commit/35fe858e4840f0a4805ec9abb708d72b9656c58b))
* streaming text, keyed siblings, text off the UI thread, frame hooks and timing ([506b1ad](https://github.com/auron-labs/mygo/commit/506b1ad55f69e7d2355d2f8023d5842afe0b455f))
* **text:** shape a growing text again only at its end ([a5d38ec](https://github.com/auron-labs/mygo/commit/a5d38ec8d09cb71ba94e9a85bb73f42b49f6c1fe))
* **ui/markdown/parser:** reuse scratch buffers in Document.Edit ([90aa626](https://github.com/auron-labs/mygo/commit/90aa62655e7f1133a87f037b2976d44597ebb7ee))
* **ui:** find a key given twice through an index, not a walk of the siblings ([dd832f5](https://github.com/auron-labs/mygo/commit/dd832f5eaf87ba0a316048f324b3c524abe3d8b6))

## [0.15.0](https://github.com/auron-labs/mygo/compare/v0.14.0...v0.15.0) (2026-12-11)


### Features

* **cmd/mygo:** Homebrew casks and AppImages from mygo build ([b3d61f8](https://github.com/auron-labs/mygo/commit/b3d61f89e569e753acac4cf9fac142b1f4b63dac))
* **cmd/mygo:** Homebrew casks and AppImages from mygo build ([c4087b0](https://github.com/auron-labs/mygo/commit/c4087b0d973cf25c110da4c08aae56c9c2dd31db))


### Bug Fixes

* **cmd/mygo:** -upload publishes the macOS installer package, but one signed for the Mac App Store ([c4087b0](https://github.com/auron-labs/mygo/commit/c4087b0d973cf25c110da4c08aae56c9c2dd31db))

## [0.14.0](https://github.com/auron-labs/mygo/compare/v0.13.0...v0.14.0) (2026-12-10)


### Features

* **audio:** play at the rate of the voice that starts the output ([#2765](https://github.com/auron-labs/mygo/issues/2765)) ([d6c290c](https://github.com/auron-labs/mygo/commit/d6c290c9a2d17404ae50d8b36d8035b5e91f8df5))
* **cli:** add targetBuildCommand, run once per desktop target ([e540a24](https://github.com/auron-labs/mygo/commit/e540a248208411a12311c3d3c1093e83b5938d57))
* **cli:** build an unsigned .ipa with ios.distribution unsigned ([#2992](https://github.com/auron-labs/mygo/issues/2992)) ([1c2bafe](https://github.com/auron-labs/mygo/commit/1c2bafe35c245d0776ea00f14a5314d613089464))
* **cli:** give the Android splash screen a dark mode color with android.splashDark ([#2997](https://github.com/auron-labs/mygo/issues/2997)) ([e1509da](https://github.com/auron-labs/mygo/commit/e1509dafa9e811936333f7f8af3f8ede2dcf0644))
* **cli:** give the iOS app its own bundle identifier with ios.identifier ([#2991](https://github.com/auron-labs/mygo/issues/2991)) ([87405be](https://github.com/auron-labs/mygo/commit/87405bec653f1ba04d86eee2b47a8c122b4167eb))
* **cmd/mygo:** keep an Android app's launcher entry under an older name with android.launcherAlias ([#2986](https://github.com/auron-labs/mygo/issues/2986)) ([7364555](https://github.com/auron-labs/mygo/commit/73645558e4c0eff84a5d8568417e120cda032bbb))
* **cmd/mygo:** let an Android app link take one path of its host ([#2987](https://github.com/auron-labs/mygo/issues/2987)) ([bcf410a](https://github.com/auron-labs/mygo/commit/bcf410af781876612311c1ece9eb162764f733d5))
* **cmd/mygo:** packages name the Linux packages they need ([#2396](https://github.com/auron-labs/mygo/issues/2396)) ([#2730](https://github.com/auron-labs/mygo/issues/2730)) ([259f9dc](https://github.com/auron-labs/mygo/commit/259f9dce10d9d67a205aad736efe726901e767d1))
* **cmd/mygo:** show Android 12's splash without the app's icon with android.hideSplashIcon ([#2988](https://github.com/auron-labs/mygo/issues/2988)) ([4be596a](https://github.com/auron-labs/mygo/commit/4be596ad7f3abfd05e72486f78866e51c177df02))
* configure HTTP proxies through session options ([#2373](https://github.com/auron-labs/mygo/issues/2373)) ([ed7102c](https://github.com/auron-labs/mygo/commit/ed7102ce04c9472539a22b4b6ab9bccc398f5b37))
* **editor:** actions on the rows of a diff's lines, and extra selected ranges ([#2868](https://github.com/auron-labs/mygo/issues/2868)) ([25270d7](https://github.com/auron-labs/mygo/commit/25270d71edab7d94337504e28a42a7dd984d19da))
* **editor:** connector bands between the sides of a split diff ([#2866](https://github.com/auron-labs/mygo/issues/2866)) ([11cd73d](https://github.com/auron-labs/mygo/commit/11cd73dc0dbdd13a3633563a737db0316f94be33))
* **editor:** one find bar for both sides of a split diff ([#2867](https://github.com/auron-labs/mygo/issues/2867)) ([95371e7](https://github.com/auron-labs/mygo/commit/95371e7036c25bbc0a14338b8345a94b9c950f47))
* **framework:** add optional Sentry tracing to errorreport ([f47ea5f](https://github.com/auron-labs/mygo/commit/f47ea5f9cf18952aa00ab7ee3b03880d99a85f9a))
* **ios:** package dark and tinted Home Screen icons ([#2538](https://github.com/auron-labs/mygo/issues/2538)) ([7411a74](https://github.com/auron-labs/mygo/commit/7411a74409ae43e4a2e3b41f5edfe6791ec86d19))
* **lottie:** add a Lottie player plugin for native UI ([#1732](https://github.com/auron-labs/mygo/issues/1732)) ([73ac7c6](https://github.com/auron-labs/mygo/commit/73ac7c65565e1ba49427c688556b1afa1bb9385f))
* **markdown:** keep the lines of a paragraph, as Options.PreserveLineBreaks says ([#2660](https://github.com/auron-labs/mygo/issues/2660)) ([53fc408](https://github.com/auron-labs/mygo/commit/53fc408a2634e7b18c15277df8de6b8bac884b33))
* **page:** lower an idle page's memory, or suspend it ([#2110](https://github.com/auron-labs/mygo/issues/2110)) ([#2115](https://github.com/auron-labs/mygo/issues/2115)) ([c330f66](https://github.com/auron-labs/mygo/commit/c330f66b8977989fbde1940af411d7c07378cf11))
* slow-frame hook in ui and optional tracing in errorreport ([3aad619](https://github.com/auron-labs/mygo/commit/3aad6195b9b906230986a5a31f760d70268a4899))
* **terminal:** shell integration for bash, fish, PowerShell, Git Bash and cmd ([733ec30](https://github.com/auron-labs/mygo/commit/733ec306d4d711b0c6403a3493f37e1bc58aa6ae))
* **terminal:** shell integration for bash, fish, PowerShell, Git Bash and cmd ([669c01c](https://github.com/auron-labs/mygo/commit/669c01cb3e11dda5d1c1c07d54ca3f4e83d863f9)), closes [#6](https://github.com/auron-labs/mygo/issues/6)
* **tray:** support macOS ⌘-drag removal and visibility control ([#2934](https://github.com/auron-labs/mygo/issues/2934)) ([b6a1e0a](https://github.com/auron-labs/mygo/commit/b6a1e0a594e0c08e63147376304f017cedccf07c))
* **ui:** add OnSlowFrame to report slow frames ([25e5fcc](https://github.com/auron-labs/mygo/commit/25e5fccf8948cdfb4e65580939351bd7b687e72a))
* **ui:** reorder tabs by dragging, and close them (TabsBase) ([#2512](https://github.com/auron-labs/mygo/issues/2512)) ([1fdaec4](https://github.com/auron-labs/mygo/commit/1fdaec4b6a4e6276b7bfb690f10cad049ced32cf))
* **updater:** include notes for skipped releases ([#2580](https://github.com/auron-labs/mygo/issues/2580)) ([f14f10c](https://github.com/auron-labs/mygo/commit/f14f10cc11039acaba7f2f4f43c3e78821ac9418))
* **updater:** offer to relaunch after an update installs in the background ([#2859](https://github.com/auron-labs/mygo/issues/2859)) ([b1a3574](https://github.com/auron-labs/mygo/commit/b1a3574466f98cac876553ede62e9027d747dc09))


### Bug Fixes

* **android:** build native modules from the module cache with Gradle 9 ([#3111](https://github.com/auron-labs/mygo/issues/3111)) ([3dd622a](https://github.com/auron-labs/mygo/commit/3dd622a5a394b02d98f4ddafe5b9ffb114ff5f01))
* **android:** do not reopen the launch URL when restoring the activity ([#2774](https://github.com/auron-labs/mygo/issues/2774)) ([6a1665f](https://github.com/auron-labs/mygo/commit/6a1665f134c535e953e9477e00328a58660df308))
* **android:** keep Back working after the activity is recreated ([#2773](https://github.com/auron-labs/mygo/issues/2773)) ([70c677c](https://github.com/auron-labs/mygo/commit/70c677cc6edeb02144b0d3666ce9c0e5b1173ad6))
* **android:** preserve key names for Ctrl and Meta shortcuts ([#2641](https://github.com/auron-labs/mygo/issues/2641)) ([6859d00](https://github.com/auron-labs/mygo/commit/6859d0059c1fa4855b2e0ababa3b9300e597267e))
* **android:** take a TV remote's OK as Enter, and its first arrow ([#2989](https://github.com/auron-labs/mygo/issues/2989)) ([2101eff](https://github.com/auron-labs/mygo/commit/2101eff005ed299241c2abdb732b5931e0fe2f73))
* **audio/flac:** compute fixed-blocksize last-frame sample number on seek ([#2719](https://github.com/auron-labs/mygo/issues/2719)) ([628c0b2](https://github.com/auron-labs/mygo/commit/628c0b2864902647a0be17b14eb5e425adff5498))
* **audio:** expose stream decoder errors ([#2728](https://github.com/auron-labs/mygo/issues/2728)) ([ef2b5e3](https://github.com/auron-labs/mygo/commit/ef2b5e371a1c4d4bf920064520a27c079cb6bd9a))
* **audio:** parenthesize ID3 synchsafe size before adding header length ([#2737](https://github.com/auron-labs/mygo/issues/2737)) ([1b7339b](https://github.com/auron-labs/mygo/commit/1b7339bf49695630bb9eca7246a044997a2801b6))
* **automation:** defer desktop socket listen until App.WhenReady ([#2723](https://github.com/auron-labs/mygo/issues/2723)) ([71d2f65](https://github.com/auron-labs/mygo/commit/71d2f650134b838a54ebdc1f257e52085efccb9e))
* **bridge:** send a source's waiting values before its end ([#2633](https://github.com/auron-labs/mygo/issues/2633)) ([a785385](https://github.com/auron-labs/mygo/commit/a7853853ba62cd20006ce765bec411a878065604))
* **ci:** keep one build and vet matrix ([17ab025](https://github.com/auron-labs/mygo/commit/17ab02512499dbf78ec19e5f0434f5c8e8cc5e1c))
* **cli:** report old module paths in migrate-ui ([b42dbeb](https://github.com/auron-labs/mygo/commit/b42dbeb32cb0ac8d7c23e59c5aa9248e4b777d95))
* **cli:** run the native UI checks when go vet fails ([3a4c9fd](https://github.com/auron-labs/mygo/commit/3a4c9fddc6a768e4387e8423be32a83e293c03c6))
* **cmd/mygo:** fail Windows signed packaging when NSIS is older than 3.08 ([#2548](https://github.com/auron-labs/mygo/issues/2548)) ([8c25d4b](https://github.com/auron-labs/mygo/commit/8c25d4b662d0a4f13589f6ce78bb0f6f76dfb389))
* **cmd/mygo:** mount the writable disk image under /tmp, so it keeps no .fseventsd ([#3073](https://github.com/auron-labs/mygo/issues/3073)) ([4429936](https://github.com/auron-labs/mygo/commit/44299365aef057815f6962eec59d4dea16c2b5cb))
* **cmd/mygo:** notify Explorer after installer hooks ([#2722](https://github.com/auron-labs/mygo/issues/2722)) ([b62f3e4](https://github.com/auron-labs/mygo/commit/b62f3e4b249db676ff7fee28b64e12bce015b4fb))
* **cmd/mygo:** retry attaching a new disk image hdiutil says has no mountable file systems ([#2954](https://github.com/auron-labs/mygo/issues/2954)) ([de9ad9e](https://github.com/auron-labs/mygo/commit/de9ad9e3b31e7acc739d06718c5f9794986573c4))
* **d3d11:** a renderer made while Prepare makes the device waits for it ([#3167](https://github.com/auron-labs/mygo/issues/3167)) ([1deba38](https://github.com/auron-labs/mygo/commit/1deba385fc5e296fc2e9be8968064815663519bc))
* **editor:** keep keyed diff annotations across line moves ([#3224](https://github.com/auron-labs/mygo/issues/3224)) ([d867074](https://github.com/auron-labs/mygo/commit/d86707411fdb196080d64e015f6c8a100014f41a))
* **framework:** fail generated releases without SENTRY_DSN ([2d9d957](https://github.com/auron-labs/mygo/commit/2d9d957873e0aaedb670925b96dc44f890360049))
* **framework:** refuse web-layout generators in native projects ([dd4d271](https://github.com/auron-labs/mygo/commit/dd4d27193b5c16f4034da768234cfc43d767e628))
* **ios:** expose popup and menu controls as accessibility buttons ([#2637](https://github.com/auron-labs/mygo/issues/2637)) ([fe1154f](https://github.com/auron-labs/mygo/commit/fe1154f78ce0dc4361fd953a7ec9024371be5576))
* **linux:** scroll a wheel by GDK's deltas: a hi-res wheel's fractions, Wayland's sideways notches ([#3077](https://github.com/auron-labs/mygo/issues/3077)) ([f695135](https://github.com/auron-labs/mygo/commit/f695135a3ead2f9be5ed18b150bf82fa01b39ced))
* **mobile:** a Sheet's detents follow SheetOptions.DetentsFunc while it shows ([#3039](https://github.com/auron-labs/mygo/issues/3039)) ([55d5933](https://github.com/auron-labs/mygo/commit/55d5933c58947696e34792305f4f953012452765))
* **mobile:** decode file URLs before opening files ([#2715](https://github.com/auron-labs/mygo/issues/2715)) ([1bba546](https://github.com/auron-labs/mygo/commit/1bba546542867daed432b5629ccbb4002492ff99))
* **native:** build a Swift module's debug build in a folder of its own ([#2561](https://github.com/auron-labs/mygo/issues/2561)) ([29ad8a5](https://github.com/auron-labs/mygo/commit/29ad8a53bc87d59ca07462e7c29da5cafe260fc6))
* **onevra:** hit a cartesian chart's category in layout units ([b7bee3a](https://github.com/auron-labs/mygo/commit/b7bee3a7550367d7d5963889fa4bca984632e201))
* **page:** Eval of statements raises no error in the page ([#1804](https://github.com/auron-labs/mygo/issues/1804)) ([914e5c6](https://github.com/auron-labs/mygo/commit/914e5c6b3e631e22f37fbbd9d1cf5f3a0a1fc2e6))
* **templates:** stop native starters requiring WebKitGTK ([2b53d77](https://github.com/auron-labs/mygo/commit/2b53d773e89553f1841464fe675e121a8dd60224))
* **terminal:** carry a Windows share in the file URL's path ([af390a9](https://github.com/auron-labs/mygo/commit/af390a9764c3b9759b9709078e7c5b2f8a673285))
* **terminal:** clear pointer state when view unmounts or remounts ([#3086](https://github.com/auron-labs/mygo/issues/3086)) ([b3f7122](https://github.com/auron-labs/mygo/commit/b3f7122f64d5a4df65ee78d973f0e7935e2f1481))
* **terminal:** harden shell integration startup and status reporting ([7225475](https://github.com/auron-labs/mygo/commit/7225475e9a3a7a3be688386388025f681ec5eca7))
* **terminal:** keep shell integration when startup files are sourced again ([9f7ccf7](https://github.com/auron-labs/mygo/commit/9f7ccf7a7d88367e0f8cdb589a98c29214cc05e9))
* **terminal:** keep shell integration when startup files are sourced again ([e64bbb5](https://github.com/auron-labs/mygo/commit/e64bbb56bf1cfd5764c1104f275222c4fad4e039))
* **text:** keep punctuation an engine trims at a line's end on the line it fits ([#3011](https://github.com/auron-labs/mygo/issues/3011)) ([94f8eca](https://github.com/auron-labs/mygo/commit/94f8eca0d6f576b20085af331033fdc1478c7f9c))
* **todo:** keep the list unchanged when saving fails ([#2787](https://github.com/auron-labs/mygo/issues/2787)) ([8b23d2c](https://github.com/auron-labs/mygo/commit/8b23d2c6486ac5b32567f26b6f2941d5ee59ea43))
* **tsgen:** treat unmarshal-only types as unknown ([#2631](https://github.com/auron-labs/mygo/issues/2631)) ([e53d57b](https://github.com/auron-labs/mygo/commit/e53d57b41b31af06c1fba34245ebfe130e404eb3))
* **ui:** a window shortcut of a typing key steps aside while a field takes text ([#3263](https://github.com/auron-labs/mygo/issues/3263)) ([42a0f01](https://github.com/auron-labs/mygo/commit/42a0f012b31e6ff1629f2c0c726f324d4e325429))
* **ui:** an element flying inside one the layout moves again goes on from where it shows ([#3136](https://github.com/auron-labs/mygo/issues/3136)) ([b796126](https://github.com/auron-labs/mygo/commit/b796126a4b3bf10b681fe62f4b67f42abd543626))
* **ui:** back closes a phone's sheet on a root page instead of leaving the app ([#3165](https://github.com/auron-labs/mygo/issues/3165)) ([2038ffd](https://github.com/auron-labs/mygo/commit/2038ffd2554a7e96cf27b100642a9431bbb6a736))
* **ui:** batch paired touch events before drawing a frame in Tester ([#3275](https://github.com/auron-labs/mygo/issues/3275)) ([5887d2c](https://github.com/auron-labs/mygo/commit/5887d2c5224fe2320713afdf9c52b566fbebc49d))
* **ui:** lay out again what the layout cache kept stale ([#3100](https://github.com/auron-labs/mygo/issues/3100)) ([88121d0](https://github.com/auron-labs/mygo/commit/88121d0e1507a253938c9d9570a43d0f8b7fe055))
* **uimigrate:** do in one run what a second run of migrate-ui changed ([#3014](https://github.com/auron-labs/mygo/issues/3014)) ([7d93962](https://github.com/auron-labs/mygo/commit/7d93962e73258286a221ae7e00f62454ae2b5995))
* **uimigrate:** no Focus TODO in a function taking an event, nor in an effect, a watch or a dynamic ([#3067](https://github.com/auron-labs/mygo/issues/3067)) ([28257b5](https://github.com/auron-labs/mygo/commit/28257b5d9b24ceaa622eee5c14b82804780b241e))
* **uimigrate:** no TODO on the parts of SelectBaseOpen and SelectBaseMultiple ([#3139](https://github.com/auron-labs/mygo/issues/3139)) ([c125ccb](https://github.com/auron-labs/mygo/commit/c125ccb9a02c4561b7e4166ba9809833c1830248))
* **uimigrate:** note pointers passed to Onevra signal parameters ([986c538](https://github.com/auron-labs/mygo/commit/986c538bde003655bd5be53db892de989f218f1f))
* **ui:** moving a select's highlight runs two options' bindings, not all ([#3076](https://github.com/auron-labs/mygo/issues/3076)) ([b0cdab4](https://github.com/auron-labs/mygo/commit/b0cdab445845c8a163bc8c36c26cf853dbb408b4))
* **ui:** scroll only the axes a box's overflow names ([aab4b6e](https://github.com/auron-labs/mygo/commit/aab4b6e47a557ed0532bc4725c8ace913a4d15da))
* **ui:** settle router transitions when animation stops ([#2652](https://github.com/auron-labs/mygo/issues/2652)) ([d7c7684](https://github.com/auron-labs/mygo/commit/d7c76847364712248958003cda432c6a6376d4d9))
* **ui:** show an SVG at one size in each element's own text color ([#3020](https://github.com/auron-labs/mygo/issues/3020)) ([ebf80e3](https://github.com/auron-labs/mygo/commit/ebf80e3c5c4b6b024be079641d912d69ae5f5078))
* **updater:** compare the fields after version numbers that differ only in leading zeros ([#2647](https://github.com/auron-labs/mygo/issues/2647)) ([8b45311](https://github.com/auron-labs/mygo/commit/8b453119d28ba700623a30ffa8ed1c922e6c3cc0))
* **updater:** let apps change or hide the error detail line ([#2632](https://github.com/auron-labs/mygo/issues/2632)) ([#2638](https://github.com/auron-labs/mygo/issues/2638)) ([58de574](https://github.com/auron-labs/mygo/commit/58de5746512c89d1210f2fc03c83b66cfbe45a28))
* **updater:** pass over the releases of a longer tag prefix ([#2304](https://github.com/auron-labs/mygo/issues/2304)) ([1dc70f4](https://github.com/auron-labs/mygo/commit/1dc70f4edd9f2133268cd92846bb07199d6e0894))
* **windows:** disable IME composition for secure text inputs ([#2941](https://github.com/auron-labs/mygo/issues/2941)) ([9609160](https://github.com/auron-labs/mygo/commit/9609160f3182faf8f89164877eff7212fe8d67f7))
* **windows:** propagate theme changes to embedded web views ([#2820](https://github.com/auron-labs/mygo/issues/2820)) ([5f9db85](https://github.com/auron-labs/mygo/commit/5f9db85321077a61da1542ddf1e3e7a11e46af69))


### Performance Improvements

* **android:** draw glyphs at whole pixels, as a TextView does ([#2983](https://github.com/auron-labs/mygo/issues/2983)) ([c31bec9](https://github.com/auron-labs/mygo/commit/c31bec94e429b0471947dccc60d9950b9fa93523))
* **d3d11:** reuse unchanged image blur textures ([#3215](https://github.com/auron-labs/mygo/issues/3215)) ([864793c](https://github.com/auron-labs/mygo/commit/864793cc0a8171fb6bdfa7e783744d2f36a8ff5e))
* **editor:** reuse the save buffer for CRLF and CR ([#3103](https://github.com/auron-labs/mygo/issues/3103)) ([fc5e7f6](https://github.com/auron-labs/mygo/commit/fc5e7f6bd0fb32bf0ec1dd35766365c4debffd62))
* **metal:** present frames whose holes stay put as soon as drawn ([#2847](https://github.com/auron-labs/mygo/issues/2847)) ([005b6ca](https://github.com/auron-labs/mygo/commit/005b6ca9f3f42ce9cfee10de6644b4de6169dae3))
* **raster:** use TextCoverage LUT and fast mask loops in glyphs ([#2792](https://github.com/auron-labs/mygo/issues/2792)) ([2fe29d6](https://github.com/auron-labs/mygo/commit/2fe29d6cf7dc20cab4a70fee318c9f13f4463691))
* **text:** blur large text shadows by three box blurs ([#2984](https://github.com/auron-labs/mygo/issues/2984)) ([6daf96a](https://github.com/auron-labs/mygo/commit/6daf96a421e54a172ff04f8e72b981ca78765a05))
* **text:** keep the glyphs of recent frames as the atlas makes room ([#2982](https://github.com/auron-labs/mygo/issues/2982)) ([f03a1f3](https://github.com/auron-labs/mygo/commit/f03a1f381c15341df3f37a03ac4993f6f676b948))
* **ui:** share combobox option results ([#3213](https://github.com/auron-labs/mygo/issues/3213)) ([98759da](https://github.com/auron-labs/mygo/commit/98759da0121ed6ebb9fc1a2348d656dcb6e333f0))
* **watch:** reuse unchanged Windows directory entries ([#3210](https://github.com/auron-labs/mygo/issues/3210)) ([345b12c](https://github.com/auron-labs/mygo/commit/345b12c3905a4e7a5a3d929977103bfe4bcd0fa7))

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
