# Independent review of `math.Float32frombits`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Float32Bits.lean) · [Comparison](../../../difftest/math/float32frombits/check.go)

Evidence SHA-256: `bd8f2d4d03bfd9314cbc05ef179a29b90cb9452644a0ae9d254b591ba03adf85`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2122aaf5aa4934a6bdbc4b1d12e6b77e19d3324a62959f87a88948369ba844b3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3758f4302b46607f1a1b28ecda29e502971af80034e57d44669b3d361f61231`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf8d57e21f2288c277c166f5957f74f41a30b1018a937931eb262ead2766257e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f1490922ef379d2e81fa55b144112f358699eb63438118b99ebb6d6bd624df2`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b600ae214fec13b130e14e5ed06210af2f68e0933e1a2815b7db91615c9fc73`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c63a3840058f24f07d1c6fe65e8f307d7c5dd8960b0bafe6fb2b3acd8f6e08d3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `43eaaf036427a26507ff4ce328dc600bdf83107d0343508d3717747bc594cb2a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4d2fa42fe6d1d6cea736073ef6728ee8e9dc9d98e08c2ebc322d67d6ad4703a8`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `250b6d5c11452d78e90410aac766667b1a660cf37035a9fe28ce7f1b679c860e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26f1380cb19fff06c4a3c821f6a0611048dffe142963f82f1d231ba9bfd9175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f18c913448c96b560aea7d8b3e61ee6c7d1a35c452e0edd9973f10c65c1430f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bac51ab8f938bd925f63dc3f65bf36c3951c626238b0ddfe0eaa2cae640e8e3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf805b296a71887859ab92a8eb38978df62d61db3fefe72c571062ff6a5165b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f07797e254f2fc1be569102c2e6676be88a39a64043ec808626fcd9f4613fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8636c5cf7e955644c4d91817e8a368e9a2ae461c936134e5628d5776274aff32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba10e445ad3303c4090095aa7d0b2bcd376840e2784f0f744b9264cd4baf780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12101c4413a756b79d3c53236a26468e4be5a2a5a89792356d1259f58191b9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcd02de7d663f4a59b396beb487bf50ad2b4acdd36e40ee2682654b2f3fc3421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e023231977de01475420ed66dca5ae9666daf831a331a4f50892481821f2a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c144fcf1c683c33fb892efe3d81aecd52bbc92076b0e8f02021ce903e292635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2432c009cc0ec9c433632dcc0554dba9abfdcc54c299ae2e0340d44be52ce9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10b3eead6c7b75265232ed42611408a7dc735c096af6c5ec97f7c55eb5adaf09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92521c0827034eb71aef29e2c87f55fb12b079d6de373284bcd7ffa0ba746ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85f95b28fd95f483c0a8640fb407953a290b830279462f4b7832f6732113cb49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02629fcd02fbc67e15dabc98fdcce37b5e17ac215d7723abda050f71011bfcbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0f8d31f1c9ef1731c86b19717259dc3f16612e24830194bd8b6a61a1f3fe12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49c2ce8fd4d294a9e0519d0058ed4cd6f8d27cb57a6b14c6c28660dd1e2079c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ec9bb163bd04eb56f33990b213914d857edacf90b8d945f453abcf4c9771ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b417b15ddb3d3343a147bef49c1b45d3e4673d9f8b21b3ab95f14dd0024eb320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bde1604cf16d3846b37e9111899b46e754953281ce747cdab09ce399b5700b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a88400d41ec6275db1b03691e4f048a87d6936627c8cea0b5166a0d4261dd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a35a8ca333420704f2b2a48737eb8bdbf9849fd944a0edfd93283792451056e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80322b82ac94f4aa28152bfd9ab7d9fac345441a000264e7b2b0c8600738d6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b91e5875044e8eb4a748d9ba32161b3608cf1890c2409ae00461da59beca9bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84413158fe78acbaa859b5240d63baa87f7729fd4e6af7171fd6451ebe37c2b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d839fafa18a808722166908f85f9bbf6c5938342a5e14b2c07c21e19f6f268d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd0d6034f187fb5abb4bf3174155f19f0ca25d60f7323e13b78be545af8149e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db585d1c8fb5b7923f61fc96a16dc5e3213712c5654f618e4f5d100c5d11b1a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43f02523bdd59a30ca9f497ea1d5c6b378fe5330c050097ab6b19e68feeb39b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a7c06334ed4b34324cc310a2c3f221681ba329807aba40922414631c7c8252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5f79279c453df2ab04804236fedfa4846019b957a7583c5066e9104c03e8b69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e1c19c8d83da3e2637640b082abbb68e1045ebc606cb449c11a6bdea7e3bc90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa32ac620f85533cc3f584bfd752f50672ddd418062ee37faf0957fb6f9b6285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ddad9077a58ef6cf4d12b0e09b72178e8e63c23d08d6d5252ae947230bd728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4637a051bf220aee063429205daa79ffc44aad661baa015a45d836fd40f733d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04ffb326071abcb3849cd16c843e6e30cd75d61ea5baaf0a994fb312c8a3ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03e338d3efeda2cba624b683ca41071696f7ab583140bf9c2b449b03ff4336c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3190d88c93c53a7b41fa38d021fea191c51b0d57d1d7523402426ce60b08e596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb41db95d5d73615950e96b91965112f3d09a1fd537d9604c3c5a6a707f5d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fdab0fe07e4eab37183e72e2f658ce628f0f4e3848c70e36f7828c2c32bd0e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd47b8290385cf160c8b3d17e7d1a49df1babd58ab089eef5b7902257e5a0e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e3206e0aa31470570ab067d1f80509b56588b600f069f03e1d784ce2dae6354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8303fa5fc11427ae1179802b3f33cc5c22ec231c93dd25657107a7ae83af0229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bcb6d61fd763ae68f28eebd26068273d1b71c0bc31dec1d8216183766b31d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ad26329af44daeadbadb284cc210149cd4a38f7c0e74cadd2a2d4e30695f813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11475c85df87821db83cbe84596871fc4cfbabf89ca5ba6e8a7aed47c69941c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `698dbed5f548c0aa9ca943a97599fed2e92f9b8ed99c25b1090faa51ef6164c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4882b68f1520a3bf0611c23e4d8ed16e826ec4c99c96c13bd84abf07db5b62aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `740f9724f3ebe085293006e7452bf53aaf16ddf8cb47f29951f68620cf7e128c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53bb801048e517ec2daea085af3759ed7d652c9aed93a4fa557d5e931a20cc11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8a6e1d754dc891006350bb23cf2814ec7807910ebfe6a85177217eb2f79de0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa103db6ca737eb71ea3af9164535b00fc65e8114ea390bbd03ef755adc100f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf9ec0f6452b4a1fd09451dfdc115bc769623520accffc33337d3add2ed7aa4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15bd08d09c7c013aa9424a9dae51ee9054b37283186e413091633a96bdb1e95e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d09b707561f469d63529f905b16abdcaf9ff040ed7f40c3038b0a0f37d9f9fcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdeec5d9555c53e5c8a663259b419bac1cdf69cfbf5ea57757c65a6c933dd428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27f0b29fc97ed4cde8abd1886ca19e8477a1f588e1222e8811e94f8ba7b8311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb823bd20f6f4c79c403f25cf27c19c2ab0af709f85ad4378cb1765d3ea2bc26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe95e034eab0a890b037fa81c8e5948bc0703ffb3f651438af36a021f54cfeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5809a1225ec63283b0d58c364bda61c322fa6565dc45ad74975cfee898f87dcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dadab3174767694fb556eb4095c7c1c96c7a941e8e28a0c32fd443d2bbd9bca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74a5c50ef82bbb01246bcc665fc1deb407bd64632099b251106996a84f69120b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df0ae6caf630b0316acc6cdf746475ad98c23bc04cbab3ca633ae37bc992b442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `137f182fcc9ed51e9bb101e6f450a73a2bbeb709c5a3dae138296c077ed64ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94b2243341e8e276a4a8032c63ba373d7ef68f1e204e97dde33e2cdd74481c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1aae44b10c1221024a2a979d00c2985209d7193d7a0c0ee46fae070085b6e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b050fdc0bd571afb3d27698fc14cd06b97790ad5bab29901e9d0101710f49daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a557c1587444b1c70594fc5d71d3b63590cda0250ce15c44f86a7ddf7104594d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d1c43c69b90270ef33fa3b1025289eaadd8fd8ba9b655093b0f586912182bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da6322364dd2cc703ab24a29088b458747df08aca679aaf02f1dce302b053ed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0920e6d5ba5eeb4712e5203e1722c0bd548d40993c2167b703877d630acdcd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921b56e3801ccc567dc5a837a63fdd5af53bdcc963813aa47e0a2cb084b26d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e971e3530dacb02d962e43186196277bfb9efe4fd9d17c29b76072d7f2538b90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ebc2ce69a27f67795a5aeb58be1f99058f904680fa62cbe8e6dbe3564248395`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54b948177ef45b8b5716106653ffd0a23fd4f76eb224c28103e4a4b38b9d8771`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49e3985710f4db6601418c430d1c14423109cfbe33ad2f53cc6bdbca84f2972a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca8416f0a587e003942ad144a123c012a55987e2d50b5661c299b4f3637d7fbe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb820efedd89077a4de514e776e27734a62a176dc33b0540f6c730bbb5e4548c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `026497c47be2bc42b485c69a1a6e54356a1eab328ae304cee40adc0c536ee325`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0df6ca85f4fe893e899a2ef633f719ba329410c38c910c3d63e159a1e6fa3f9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0efcd47ea427360212c1bfa5fc31d0f0acb256d74c44e0f7f0f45352a72c4c4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be55fdf74362402f397b0b8032349ae3eea3a2490a23f9798da77a5b12a9e36b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c76edec2d8a1e6c38ca5093941cd58fa2e749b5e86bffa33c7ef9f624b20c879`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fba7521b37c44fa1cea2a9fb202c925a337a4a10da086a72262e64539eb30745`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ad36e16e770cf4673c9cc0ac61b458180a81cdcd0a15a6d8111602bed4557db`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e980cc64e22f1d171eb70e9d94f9af17f402e819b47e74c26674e63aab7b238e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11b17e9b050f300ea3a44460fb5876f270d7cc3a1efc33e90eb3070a652084ff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0dbe5c742b756cc5f7c80450604a8d733e96ecdfa5c9ad4bb3546b38504127e9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f900980fdd637bbd5ce9391ef96e39c28da512c3aeb4d545a7974895dae0abbd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fcbabc723f850132fe3d062b62575d03f46bd2f19bf7488a4d1b5007913cb19`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e489c55b826d0ec125b1fde7c4a2af03229cc9bd9491bc1e9e9deeed1f56caee`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3582859a121650b78257b64003b6cf5f862d2a0e56a7caaad7ff22bd79e60c53`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5b674c53a09956bb470a0bcfff7b1d74cc426d05b8e9a270dac6ac17d4e1197`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f922ea4b5b81bc8999d105317699d770d3ad3d29aaef08da41388b4120febc66`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c7848b13d6ddde209d7282fb5cedb6fb65e4a5759dd7544d8442742ec8fcf92`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ea974c5126c26ab98010cab0da4b00f5ef7f5755925a5e40fba1f8eb03ed93d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4db17181ebf0de283b1eb8568ee0e40a583e48fae8ebfbd24633f317bd9e8ea`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cff3efc8d12be04d7b3bda513dca3b11e544189cdf7a27d887cca289c456fab7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a50caf54c847085b03522e05b21a33547149f372104dcf735d96b312b577d719`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1cdc4cf75102c179ea47c48fa03d82931279617c417742070a8abfeae26164e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db6376b46bec798b8544f739a3e3e1acc940bdee54a1b435f0faed5a3437f00b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a788d22d7a3ffa3bcaf0c4a58141a04197479d718c7889e6f572f359941fc33`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9e1bece7e861d6f8917250c884aaa45d7e8817d8607a41b65bf4a8b5e551947`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c909d087e762388f0513775c94b88ee86446e36a4ee8becda57b0f10fc9da8d2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24a484c7fdc3e767c271a73fad1469f0a630f50c5564e69b5658b2d3e377cec8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6025fda3b471b3f3da556876e5af3cb146497729e45719de74175c0cb15c0b10`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acb319a6f376b8c161ff85058e8a621601085d31dc10973a299f9bcd282e6406`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3cb09318fa8735ba538d3332daa4d5701974543e1507537a9533677636101bd7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `05080236f3a7c7c23ea4996aa9dfec8f9a34c4ec04b06b18a85462e7eedf250e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d7e79b4a5c7aa848e47c4f866f373a2aeb03529308e3d3c4c37a9f02048e9c08`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47f9c542198397eca2e255f0218bcfad0e876904477a6ea9a78fbb68b300c481`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `92825ec40515861e9da0a98003e5585c6c682e85f9b36e6f0812dd98e0295d7e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e446265aa753c77ad23b264d21b13a1b0347045c18106a6e9fb4683b5045c098`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4bc05458d62cf8a619be736fafbe9cad2291f685b532e87ec257e87252e9c211`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `078c49111b2f3799ef263e44bc01b36a5a157ce57c0d766cb9971df6ce90f178`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `978761e786f28abc513415838b0ca0f859aa6b43562e96e5bfbc3afe4819cb77`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7ea114b23a2028cafd10ec6453f4230696d3dea84bd8b3a5d76b858730ac2d8f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `68d57d967106e03d64784a35809d87f00d8b6b60239af751a5199668c5859005`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1d5b4c86821abaf04b4be6b748cb4216762c4c94572a5ec489c486171afe24b8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e1e5e6c79d101d63376141c1f5ab5fe6c3af2fd4aca5a7e55391798dee56259f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a4e7323bc8195987033b5b39a70d08b4ad0754c6798f18c3725949d60a3e1b1e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6aaffc0bfe482d10dbf29b85b5d05db6757f5795e0782da042e1bd8230b9a8fb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `807b0f089ef3b4689ad6e84eea55e6272dd8035623804793ca5489480484984e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `da3f04ce11fdb73eb299fa8b266443f4b87f44f5e9e311b60f5c7bdd30cbc469`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fe0ea3066327b8cd7dd5775a453bbcad22288c025af9bfb0d2f7b288463a316c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ac10f12aec029608ea9015523bb1b85fe79eba7bebb6ae7ba87b5872d4d03192`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7c06bbe5c2c523ab69471e67259b31a110e937a4a60215be8fd3e7b69b4c409`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff65fd729d8d7d583dc951dadd50b697b1efc35963d926c90e55943615fa1353`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `eafd913ae1566a66f2f07e5a8b18487de969f8df33398e4e7c08c58992668a03`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `973d69c0b5e3248c2a940315cd7476859581df987c07c146fd42297a46ccaba8`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `b3ac4fbb20e430451e03efb5a30c428e39c2737065e1ad3194ffd8f008c0ff16`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `38d471741458cc0eb69861fc7857c851463c317e105b2dc633599970a11fe3b3`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `302b459a4c3ec619d0ecf168cbb4dc7ad4db2b5eaf4e00074a7a538acbe894ec`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `a59a682a05bfd07c1496cac35f3b402f67f04a30ecee66da1ec88d412d76e39d`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `80dc850118d91b4e9adf544c2bcf4a6ae0a489e44d739b2e5f4d21ef1c2fed74`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `052b96d6b02121790994d350b9cf389027d8ee1e15ec8000ce932ddfa01080f6`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `bcad8dbd450205ba64568da50a882d4822189017768939b94abd7648680b7613`.

On 2026-11-26, a separate Codex reviewer checked that the pinned pointer conversion reinterprets the native uint32 word as float32. The theorem preserves the exact encoded word and proves the inverse round trip. The model represents native layout by the stored word, and the Go check exercises storage using native-endian bytes independently of the two conversion functions. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/unsafe.go#L26-L30)

The direct comparison and round trip agreed on 60,024 inputs per mode on Go 1.27.0, darwin/arm64. This includes normal and intrinsics-disabled compilation, 24 boundaries, and samples from seeds 17, 2718 and 65537. The control observed zero real failures on eight words. A mutant that canonicalizes NaNs to 0x7fc00000 failed on 0xffc00002 and 0x7f800001. [Reviewer program](controls/Float32/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Float32/main.go
```
