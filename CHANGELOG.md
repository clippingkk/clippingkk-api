
<a name="4.0.5"></a>
## [4.0.5](https://github.com/clippingkk/clippingkk-api/compare/4.0.4...4.0.5) (2022-09-14)

### Feat

* **nft:** add nft
* **nft:** add nft data struct response for user
* **nfts:** add ploygon and eth nfts


<a name="4.0.4"></a>
## [4.0.4](https://github.com/clippingkk/clippingkk-api/compare/4.0.3...4.0.4) (2022-09-06)

### Chore

* **changelog:** update changelog

### Feat

* **nft:** add moralis api for nft request

### Fix

* **ci:** fix db init in ci stage
* **ci:** fix ci file
* **clippings:** fix testcase in clippings
* **sentry:** fix sentry dsn

### Pull Requests

* Merge pull request [#290](https://github.com/clippingkk/clippingkk-api/issues/290) from clippingkk/feat/web3-nft


<a name="4.0.3"></a>
## [4.0.3](https://github.com/clippingkk/clippingkk-api/compare/4.0.2...4.0.3) (2022-09-06)

### Fix

* **apple:** fix apple login issue and update some code
* **ci:** trying to fix ci
* **ci:** remove container in github action ci
* **go:** try to fix ci

### Perf

* **clippings:** improve insert clippings performance


<a name="4.0.2"></a>
## [4.0.2](https://github.com/clippingkk/clippingkk-api/compare/4.0.1...4.0.2) (2022-06-27)

### Fix

* **ci:** disable cgo in ci
* **ci:** fix file need by ci
* **public:** skip random index if source dataset less than 4

### Perf

* **http:** add br compression alg support


<a name="4.0.1"></a>
## [4.0.1](https://github.com/clippingkk/clippingkk-api/compare/4.0.0...4.0.1) (2022-05-10)

### Feat

* **auth:** update bind external account flow


<a name="4.0.0"></a>
## [4.0.0](https://github.com/clippingkk/clippingkk-api/compare/3.4.17...4.0.0) (2022-05-09)

### Feat

* **apple:** add sign in with apple support
* **apple:** add signin with apple
* **web3:** add web3 support

### Pull Requests

* Merge pull request [#289](https://github.com/clippingkk/clippingkk-api/issues/289) from clippingkk/feat/web3


<a name="3.4.17"></a>
## [3.4.17](https://github.com/clippingkk/clippingkk-api/compare/3.4.16...3.4.17) (2022-04-23)

### Fix

* **ios:** add ios device id column
* **public:** fix public clippings random getter


<a name="3.4.16"></a>
## [3.4.16](https://github.com/clippingkk/clippingkk-api/compare/3.4.15...3.4.16) (2022-03-25)

### Feat

* **export:** update export ratelimit to 3.minutes


<a name="3.4.15"></a>
## [3.4.15](https://github.com/clippingkk/clippingkk-api/compare/3.4.14...3.4.15) (2022-03-23)

### Feat

* **go:** upgrade to go[@1](https://github.com/1).18

### Fix

* **user:** hide phone number in username


<a name="3.4.14"></a>
## [3.4.14](https://github.com/clippingkk/clippingkk-api/compare/3.4.13...3.4.14) (2022-03-09)

### Chore

* **changelog:** update changelog

### Feat

* **deps:** update deps


<a name="3.4.13"></a>
## [3.4.13](https://github.com/clippingkk/clippingkk-api/compare/3.4.12...3.4.13) (2022-02-28)

### Fix

* **book:** fix testcase in book
* **clipping:** fix clipping creator `deletedAt` column

### Prof

* **user:** reduce `select user` call by cache

### Refactor

* **comment:** use ent to replace gorm

### Pull Requests

* Merge pull request [#288](https://github.com/clippingkk/clippingkk-api/issues/288) from clippingkk/prof/redis-cache


<a name="3.4.12"></a>
## [3.4.12](https://github.com/clippingkk/clippingkk-api/compare/3.4.11...3.4.12) (2022-02-12)

### Feat

* **clipping:** add edit and delete mutation for clipping struct

### Fix

* **clipping:** fix change clipping bookid data confused issue


<a name="3.4.11"></a>
## [3.4.11](https://github.com/clippingkk/clippingkk-api/compare/3.4.10...3.4.11) (2022-02-11)

### Fix

* **reaction:** fix delete reaction response


<a name="3.4.10"></a>
## [3.4.10](https://github.com/clippingkk/clippingkk-api/compare/3.4.9...3.4.10) (2022-02-11)

### Feat

* **deps:** update deps
* **user:** add delete user account job
* **user:** add delete user mutation


<a name="3.4.9"></a>
## [3.4.9](https://github.com/clippingkk/clippingkk-api/compare/3.4.8...3.4.9) (2022-01-05)

### Feat

* **reaction:** update reaction action


<a name="3.4.8"></a>
## [3.4.8](https://github.com/clippingkk/clippingkk-api/compare/3.4.7...3.4.8) (2022-01-04)

### Feat

* **reaction:** update reaction new field

### Fix

* **books:** add required to a params

### Test

* **reaction:** add more testcase for reaction struct


<a name="3.4.7"></a>
## [3.4.7](https://github.com/clippingkk/clippingkk-api/compare/3.4.6...3.4.7) (2021-12-29)

### Chore

* **clippings:** add book testcase in clippings

### Fix

* **report:** reduce report cache ttl


<a name="3.4.6"></a>
## [3.4.6](https://github.com/clippingkk/clippingkk-api/compare/3.4.5...3.4.6) (2021-12-25)

### Fix

* **auth:** fix cli auth in request


<a name="3.4.5"></a>
## [3.4.5](https://github.com/clippingkk/clippingkk-api/compare/3.4.4...3.4.5) (2021-12-23)

### Fix

* **books:** fix sort issue


<a name="3.4.4"></a>
## [3.4.4](https://github.com/clippingkk/clippingkk-api/compare/3.4.3...3.4.4) (2021-12-23)

### Feat

* **sentry:** add sentry report when graphql error

### Fix

* **report:** sort report books by last reading at time

### Refactor

* **app:** update code


<a name="3.4.3"></a>
## [3.4.3](https://github.com/clippingkk/clippingkk-api/compare/3.4.2...3.4.3) (2021-12-20)

### Fix

* **books:** early return


<a name="3.4.2"></a>
## [3.4.2](https://github.com/clippingkk/clippingkk-api/compare/3.4.1...3.4.2) (2021-12-20)

### Feat

* **api:** add `claimPublicAPI` method to support cli access
* **book:** response books with last reading at sort
* **books:** response books with last read at
* **config:** add config
* **deps:** update deps

### Pull Requests

* Merge pull request [#287](https://github.com/clippingkk/clippingkk-api/issues/287) from clippingkk/feat/books_last_at


<a name="3.4.1"></a>
## [3.4.1](https://github.com/clippingkk/clippingkk-api/compare/3.4.0...3.4.1) (2021-12-14)

### Fix

* **clippings:** some api add ensure auth flow


<a name="3.4.0"></a>
## [3.4.0](https://github.com/clippingkk/clippingkk-api/compare/3.3.11...3.4.0) (2021-12-13)

### Feat

* **auth:** add expireAt in jwt


<a name="3.3.11"></a>
## [3.3.11](https://github.com/clippingkk/clippingkk-api/compare/3.3.10...3.3.11) (2021-12-07)

### Chore

* **changelog:** update changelog

### Feat

* **analysis:** update timeline analysis
* **user:** add reading timeline for user analysis data

### Fix

* **analysis:** update analysis timeline
* **square:** fix sql

### Refactor

* **qiniu:** change qiniu sdk

### Pull Requests

* Merge pull request [#286](https://github.com/clippingkk/clippingkk-api/issues/286) from clippingkk/feat/timeline


<a name="3.3.10"></a>
## [3.3.10](https://github.com/clippingkk/clippingkk-api/compare/3.3.9...3.3.10) (2021-11-25)

### Feat

* **deps:** update deps

### Fix

* **domain:** fix domain fetcher


<a name="3.3.9"></a>
## [3.3.9](https://github.com/clippingkk/clippingkk-api/compare/3.3.8...3.3.9) (2021-11-23)

### Chore

* **book:** code change

### Feat

* **misc:** add testcase for misc
* **misc:** add testcase
* **user:** add domain support


<a name="3.3.8"></a>
## [3.3.8](https://github.com/clippingkk/clippingkk-api/compare/3.3.7...3.3.8) (2021-11-04)

### Fix

* **build:** fix build script and update deps


<a name="3.3.7"></a>
## [3.3.7](https://github.com/clippingkk/clippingkk-api/compare/3.3.6...3.3.7) (2021-11-04)

### Fix

* **auth:** fix expired status
* **mocks:** fix mocks
* **search:** search only for authorized user


<a name="3.3.6"></a>
## [3.3.6](https://github.com/clippingkk/clippingkk-api/compare/3.3.5...3.3.6) (2021-09-05)

### Fix

* **mp:** fix mp color variable


<a name="3.3.5"></a>
## [3.3.5](https://github.com/clippingkk/clippingkk-api/compare/3.3.4...3.3.5) (2021-09-05)

### Fix

* **mp:** fix query escape


<a name="3.3.4"></a>
## [3.3.4](https://github.com/clippingkk/clippingkk-api/compare/3.3.3...3.3.4) (2021-09-05)

### Feat

* **mp:** add line color as params in mp qrcode

### Refactor

* **mp:** upgrade mp sdk


<a name="3.3.3"></a>
## [3.3.3](https://github.com/clippingkk/clippingkk-api/compare/3.3.2...3.3.3) (2021-09-01)

### Feat

* **clipping:** update clipping insert query and fix webhook issue
* **go:** upgrade go version

### Fix

* **auth:** block unauth request in auth middleware
* **user:** fix user avatar issue


<a name="3.3.2"></a>
## [3.3.2](https://github.com/clippingkk/clippingkk-api/compare/3.3.1...3.3.2) (2021-08-24)

### Feat

* **webhook:** add webhook support

### Fix

* **webhook:** add url validator and add content type in webhook


<a name="3.3.1"></a>
## [3.3.1](https://github.com/clippingkk/clippingkk-api/compare/3.3.0...3.3.1) (2021-08-23)

### Fix

* **user_connects:** fix user connect relations


<a name="3.3.0"></a>
## [3.3.0](https://github.com/clippingkk/clippingkk-api/compare/3.2.3...3.3.0) (2021-08-20)

### Fat

* **fan:** add isFan in user response

### Feat

* **deps:** upgrade deps
* **tracking:** add request user id

### Refactor

* **github:** refactor github login method
* **square:** update square fetcher


<a name="3.2.3"></a>
## [3.2.3](https://github.com/clippingkk/clippingkk-api/compare/3.2.2...3.2.3) (2021-08-13)

### Chore

* **go:** mod tidy

### Feat

* **auth:** allow user to query others profile
* **tracing:** update uptrace config
* **user:** add follows
* **user:** add follow user func

### Pull Requests

* Merge pull request [#285](https://github.com/clippingkk/clippingkk-api/issues/285) from clippingkk/feat/follow


<a name="3.2.2"></a>
## [3.2.2](https://github.com/clippingkk/clippingkk-api/compare/3.2.1...3.2.2) (2021-06-18)

### Feat

* **trace:** add otel trace


<a name="3.2.1"></a>
## [3.2.1](https://github.com/clippingkk/clippingkk-api/compare/3.2.0...3.2.1) (2021-06-18)

### Feat

* **clipping:** add sibling of clippings field

### Fix

* **rss:** respect privacy


<a name="3.2.0"></a>
## [3.2.0](https://github.com/clippingkk/clippingkk-api/compare/3.1.2...3.2.0) (2021-06-18)

### Feat

* **rss:** add user recent clippings rss interface

### Fix

* **clipping:** 修复后续上传同书名的 clipping 不能正确选择到图书的问题
* **uptrace:** fix uptrace middleware order


<a name="3.1.2"></a>
## [3.1.2](https://github.com/clippingkk/clippingkk-api/compare/3.1.1...3.1.2) (2021-06-04)

### Fix

* **schema:** fix schema


<a name="3.1.1"></a>
## [3.1.1](https://github.com/clippingkk/clippingkk-api/compare/3.1.0...3.1.1) (2021-06-04)

### Chore

* **3.1.0:** release

### Fix

* **auth:** fix testcase


<a name="3.1.0"></a>
## [3.1.0](https://github.com/clippingkk/clippingkk-api/compare/3.0.5...3.1.0) (2021-06-04)

### Feat

* **book:** add reading duration in book
* **deps:** update deps
* **export:** add notion export
* **export:** add notion wirter to side job
* **export:** add notion exporter

### Fix

* **export:** add more doc about notion export

### Pull Requests

* Merge pull request [#281](https://github.com/clippingkk/clippingkk-api/issues/281) from clippingkk/dependabot/add-v2-config-file
* Merge pull request [#284](https://github.com/clippingkk/clippingkk-api/issues/284) from clippingkk/feat/book-duration
* Merge pull request [#283](https://github.com/clippingkk/clippingkk-api/issues/283) from clippingkk/feat/notion-export


<a name="3.0.5"></a>
## [3.0.5](https://github.com/clippingkk/clippingkk-api/compare/3.0.4...3.0.5) (2021-05-21)

### Feat

* **book:** allow fetch other user's book info


<a name="3.0.4"></a>
## [3.0.4](https://github.com/clippingkk/clippingkk-api/compare/3.0.3...3.0.4) (2021-05-13)

### Fix

* **book:** ignore empty book_id


<a name="3.0.3"></a>
## [3.0.3](https://github.com/clippingkk/clippingkk-api/compare/3.0.2...3.0.3) (2021-05-13)

### Fix

* **auth:** fix phone with country code


<a name="3.0.2"></a>
## [3.0.2](https://github.com/clippingkk/clippingkk-api/compare/3.0.1...3.0.2) (2021-05-12)

### Chore

* **changelog:** update changelog

### Feat

* **auth:** update profile now can reset user name
* **pkg:** update pkgs

### Fix

* **auth:** check phone number has be taken or not before bind
* **leancloud:** remove unused token
* **user:** fix user name updator


<a name="3.0.1"></a>
## [3.0.1](https://github.com/clippingkk/clippingkk-api/compare/3.0.0...3.0.1) (2021-05-08)

### Feat

* **auth:** add bind phone method
* **uptrace:** add uptrace

### Fix

* **auth:** fix bind phone method
* **ci:** remove unused container
* **ci:** fix ci stage
* **ci:** try to add ci
* **ci:** remove legacy db migratior
* **ci:** fix ci issue
* **db:** fix db schema
* **externalAccount:** update external account
* **reaction:** fix schema


<a name="3.0.0"></a>
## [3.0.0](https://github.com/clippingkk/clippingkk-api/compare/2.9.13...3.0.0) (2021-04-29)

### Feat

* **auth:** add sms check
* **auth:** add phone login by auth
* **ent:** add ent

### Test

* **auth:** add auth test after signup


<a name="2.9.13"></a>
## [2.9.13](https://github.com/clippingkk/clippingkk-api/compare/2.9.12...2.9.13) (2021-04-26)

### Feat

* **deps:** update deps
* **sentry:** allow sentry trace
* **sentry:** upgrade sentry

### Fix

* **wechat:** add distribute lock for wechat bind


<a name="2.9.12"></a>
## [2.9.12](https://github.com/clippingkk/clippingkk-api/compare/2.9.11...2.9.12) (2021-04-21)

### Fix

* **wechat:** DO NOT REBIND wechat account when user binded


<a name="2.9.11"></a>
## [2.9.11](https://github.com/clippingkk/clippingkk-api/compare/2.9.10...2.9.11) (2021-04-09)

### Fix

* **user:** fix error


<a name="2.9.10"></a>
## [2.9.10](https://github.com/clippingkk/clippingkk-api/compare/2.9.9...2.9.10) (2021-04-09)

### Fix

* **apple:** fix apple login but not tested
* **user:** auth by lower case


<a name="2.9.9"></a>
## [2.9.9](https://github.com/clippingkk/clippingkk-api/compare/2.9.8...2.9.9) (2021-03-19)

### Fix

* **user:** delete user by soft delete


<a name="2.9.8"></a>
## [2.9.8](https://github.com/clippingkk/clippingkk-api/compare/2.9.7...2.9.8) (2021-03-16)

### Fix

* **registry:** fix send mail method

### Pull Requests

* Merge pull request [#276](https://github.com/clippingkk/clippingkk-api/issues/276) from clippingkk/fix/registry-mail


<a name="2.9.7"></a>
## [2.9.7](https://github.com/clippingkk/clippingkk-api/compare/2.9.6...2.9.7) (2021-03-14)

### Fix

* **book:** fix overflow


<a name="2.9.6"></a>
## [2.9.6](https://github.com/clippingkk/clippingkk-api/compare/2.9.5...2.9.6) (2021-03-14)

### Feat

* **book:** add random clipping in book
* **pkg:** update pkg
* **user:** add reset password mutation

### Fix

* **auth:** remove debug log

### Pull Requests

* Merge pull request [#271](https://github.com/clippingkk/clippingkk-api/issues/271) from clippingkk/feat/reset-pwd


<a name="2.9.5"></a>
## [2.9.5](https://github.com/clippingkk/clippingkk-api/compare/2.9.4...2.9.5) (2021-03-09)

### Fix

* **auth:** remove decoded space


<a name="2.9.4"></a>
## [2.9.4](https://github.com/clippingkk/clippingkk-api/compare/2.9.3...2.9.4) (2021-03-09)

### Chore

* **2.9.3:** release 2.9.3

### Feat

* **log:** add simple token log


<a name="2.9.3"></a>
## [2.9.3](https://github.com/clippingkk/clippingkk-api/compare/2.9.2...2.9.3) (2021-03-09)

### Chore

* **log:** remove log

### Feat

* **xauth:** add xauth method and add clippings query resolver

### Fix

* **auth:** fix simple auth
* **auth:** fix auth aes256 issue


<a name="2.9.2"></a>
## [2.9.2](https://github.com/clippingkk/clippingkk-api/compare/2.9.1...2.9.2) (2021-03-05)

### Feat

* **http:** remove bindata and update cros


<a name="2.9.1"></a>
## [2.9.1](https://github.com/clippingkk/clippingkk-api/compare/2.9.0...2.9.1) (2021-02-28)

### Feat

* **go:** upgrade go version to 1.16 and adopt to embed feature
* **user:** add recent 3month reading books


<a name="2.9.0"></a>
## [2.9.0](https://github.com/clippingkk/clippingkk-api/compare/2.8.1...2.9.0) (2021-02-27)

### Feat

* **admin:** add rate limit for export data
* **deps:** upgrade to goworkers2
* **export:** add export to flomo

### Fix

* **export:** support all data dump to flomo


<a name="2.8.1"></a>
## [2.8.1](https://github.com/clippingkk/clippingkk-api/compare/v2.8.0...2.8.1) (2021-02-23)

### Feat

* **user:** remove last avatar before update user avatar


<a name="v2.8.0"></a>
## [v2.8.0](https://github.com/clippingkk/clippingkk-api/compare/2.7.2...v2.8.0) (2021-02-23)

### Feat

* **graphql:** update graphql schema
* **user:** add bio for user schema
* **weread:** try to simulate weread login logic
* **weread:** add weread crawler support solve [#243](https://github.com/clippingkk/clippingkk-api/issues/243)


<a name="2.7.2"></a>
## [2.7.2](https://github.com/clippingkk/clippingkk-api/compare/2.7.1...2.7.2) (2021-02-02)

### Fix

* **reaction:** add guard for reaction create and delete


<a name="2.7.1"></a>
## [2.7.1](https://github.com/clippingkk/clippingkk-api/compare/2.7.0...2.7.1) (2021-02-01)

### Fix

* **reaction:** fix creator anonymous in reaction


<a name="2.7.0"></a>
## [2.7.0](https://github.com/clippingkk/clippingkk-api/compare/2.6.7...2.7.0) (2021-01-29)

### Feat

* **api:** add remove reaction and fetch reactions api
* **clipping:** add source column in clipping
* **reaction:** add testcase
* **reaction:** solve [#229](https://github.com/clippingkk/clippingkk-api/issues/229)

### Fix

* **ci:** remove deploy stage

### Pull Requests

* Merge pull request [#230](https://github.com/clippingkk/clippingkk-api/issues/230) from clippingkk/feat/reaction


<a name="2.6.7"></a>
## [2.6.7](https://github.com/clippingkk/clippingkk-api/compare/2.6.6...2.6.7) (2021-01-25)

### Feat

* **deps:** update deps
* **http:** remove legacy code
* **http:** remove legacy code
* **iris:** remove iris

### Fix

* **public:** fix public book query


<a name="2.6.6"></a>
## [2.6.6](https://github.com/clippingkk/clippingkk-api/compare/2.6.5...2.6.6) (2021-01-08)

### Chore

* **release:** release 2.6.5

### Fix

* **external:** fix bind wechat key and add testcase
* **report:** add userid for cache key in report yearly api

### Perf

* **build:** reduce bundle size in build stage
* **report:** add cache for yearly report data

### Test

* **report:** add report testcase

### Tests

* **clippings:** add testcase for toggle clippings visible


<a name="2.6.5"></a>
## [2.6.5](https://github.com/clippingkk/clippingkk-api/compare/2.6.4...2.6.5) (2020-12-26)

### Chore

* **changelog:** generate changelog

### Feat

* **public:** add random fetcher

### Fix

* **public:** fix random fetcher
* **schema:** fix args
* **search:** fix search result may has other users content


<a name="2.6.4"></a>
## [2.6.4](https://github.com/clippingkk/clippingkk-api/compare/2.6.3...2.6.4) (2020-12-20)

### Fix

* **search:** fix search chain


<a name="2.6.3"></a>
## [2.6.3](https://github.com/clippingkk/clippingkk-api/compare/2.6.2...2.6.3) (2020-12-20)

### Fix

* **search:** only logged user can search their own data


<a name="2.6.2"></a>
## [2.6.2](https://github.com/clippingkk/clippingkk-api/compare/2.6.1...2.6.2) (2020-12-15)

### Chore

* **release:** release 2.6.1

### Feat

* **search:** add search section

### Fix

* **search:** add limit for search


<a name="2.6.1"></a>
## [2.6.1](https://github.com/clippingkk/clippingkk-api/compare/2.6.0...2.6.1) (2020-12-07)

### Feat

* **comment:** set lowest limit to 40 words


<a name="2.6.0"></a>
## [2.6.0](https://github.com/clippingkk/clippingkk-api/compare/2.5.5...2.6.0) (2020-12-05)

### Feat

* **report:** add yearly report data api


<a name="2.5.5"></a>
## [2.5.5](https://github.com/clippingkk/clippingkk-api/compare/2.5.4...2.5.5) (2020-11-20)

### Fix

* **square:** sort square data by id desc


<a name="2.5.4"></a>
## [2.5.4](https://github.com/clippingkk/clippingkk-api/compare/2.5.3...2.5.4) (2020-11-18)

### Ci

* **fix:** fix build stage ci issue


<a name="2.5.3"></a>
## [2.5.3](https://github.com/clippingkk/clippingkk-api/compare/2.5.2...2.5.3) (2020-11-18)

### Ci

* **fix:** fix ci env setting


<a name="2.5.2"></a>
## [2.5.2](https://github.com/clippingkk/clippingkk-api/compare/2.5.1...2.5.2) (2020-11-18)

### Feat

* **log:** update log and sentry info
* **log:** add sentry log hook


<a name="2.5.1"></a>
## [2.5.1](https://github.com/clippingkk/clippingkk-api/compare/2.5.0...2.5.1) (2020-11-15)

### Feat

* **clipping:** add api for toggle clipping visible attribute


<a name="2.5.0"></a>
## [2.5.0](https://github.com/clippingkk/clippingkk-api/compare/2.4.2...2.5.0) (2020-11-12)

### Feat

* **analysis:** add monthly analysis data
* **discovery:** add featured clippings api

### Fix

* **comment:** fix comment shcema and resolver


<a name="2.4.2"></a>
## [2.4.2](https://github.com/clippingkk/clippingkk-api/compare/2.4.1...2.4.2) (2020-11-06)

### Fix

* **auth:** fix signup password generator


<a name="2.4.1"></a>
## [2.4.1](https://github.com/clippingkk/clippingkk-api/compare/2.4.0...2.4.1) (2020-11-06)

### Fix

* **worker:** repsect redis config in env in worker module


<a name="2.4.0"></a>
## [2.4.0](https://github.com/clippingkk/clippingkk-api/compare/2.3.4...2.4.0) (2020-11-06)

### Fix

* **config:** model.initDB respect env config


<a name="2.3.4"></a>
## [2.3.4](https://github.com/clippingkk/clippingkk-api/compare/2.3.3...2.3.4) (2020-11-06)

### Feat

* **comment:** add comment service
* **comment:** update comment service
* **db:** get db url from env
* **redis:** update redis connection config

### Fix

* **comment:** fix sql
* **comment:** fix sql

### Test

* **comment:** add comments testcase


<a name="2.3.3"></a>
## [2.3.3](https://github.com/clippingkk/clippingkk-api/compare/2.3.2...2.3.3) (2020-11-04)

### Feat

* **admin:** add unchecked books in admin panel


<a name="2.3.2"></a>
## [2.3.2](https://github.com/clippingkk/clippingkk-api/compare/2.3.1...2.3.2) (2020-11-01)

### Fix

* **clippings:** fix fetch data condition with visible


<a name="2.3.1"></a>
## [2.3.1](https://github.com/clippingkk/clippingkk-api/compare/2.3.0...2.3.1) (2020-11-01)

### Feat

* **clippings:** update clippings data_id unique keys

### Fix

* **db:** remove db unique index due to db error throwed


<a name="2.3.0"></a>
## [2.3.0](https://github.com/clippingkk/clippingkk-api/compare/2.2.12...2.3.0) (2020-11-01)

### Feat

* **apple:** add apple auth support
* **apple:** add apple login method but not release
* **apple:** add apple unique column
* **clipping:** add visible option in upload
* **clipping:** add clippings testcase
* **clippings:** add visible in schema
* **clippings:** update schema
* **dep:** upgrade deps

### Fix

* **ci:** fix testing db
* **ci:** fix ci test
* **db:** add clippings unique constraint

### Refactor

* **clipping:** remove useless db call at create clippings

### Test

* **auth:** add auth testcase


<a name="2.2.12"></a>
## [2.2.12](https://github.com/clippingkk/clippingkk-api/compare/2.2.11...2.2.12) (2020-10-08)

### Feat

* **wechat:** remove wechat qrcode api authorizator


<a name="2.2.11"></a>
## [2.2.11](https://github.com/clippingkk/clippingkk-api/compare/2.2.10...2.2.11) (2020-09-30)

### Fix

* **clippings:** set fetch clippings pagination as id desc


<a name="2.2.10"></a>
## [2.2.10](https://github.com/clippingkk/clippingkk-api/compare/2.2.9...2.2.10) (2020-09-29)

### Fix

* **workers:** update unbind background jobs


<a name="2.2.9"></a>
## [2.2.9](https://github.com/clippingkk/clippingkk-api/compare/2.2.8...2.2.9) (2020-09-29)

### Chore

* **changelog:** generate changelog

### Fix

* **auth:** fix mp auth user load


<a name="2.2.8"></a>
## [2.2.8](https://github.com/clippingkk/clippingkk-api/compare/2.2.7...2.2.8) (2020-09-29)

### Fix

* **mail:** update mail content


<a name="2.2.7"></a>
## [2.2.7](https://github.com/clippingkk/clippingkk-api/compare/2.2.6...2.2.7) (2020-09-29)

### Feat

* **mail:** update verify mail content

### Fix

* **mail:** update mail content


<a name="2.2.6"></a>
## [2.2.6](https://github.com/clippingkk/clippingkk-api/compare/2.2.5...2.2.6) (2020-09-28)

### Feat

* **github:** support github login

### Fix

* **auth:** fix github auth issue


<a name="2.2.5"></a>
## [2.2.5](https://github.com/clippingkk/clippingkk-api/compare/2.2.4...2.2.5) (2020-09-28)

### Fix

* **clipping:** fix clipping updator


<a name="2.2.4"></a>
## [2.2.4](https://github.com/clippingkk/clippingkk-api/compare/2.2.3...2.2.4) (2020-09-28)

### Feat

* **ci:** remove artifacts upload

### Fix

* **clipping:** update book id by title equals


<a name="2.2.3"></a>
## [2.2.3](https://github.com/clippingkk/clippingkk-api/compare/2.2.2...2.2.3) (2020-09-27)

### Feat

* **clipping:** add api for update clipping book id


<a name="2.2.2"></a>
## [2.2.2](https://github.com/clippingkk/clippingkk-api/compare/2.2.1...2.2.2) (2020-09-27)

### Feat

* **newrelic:** add newrelic


<a name="2.2.1"></a>
## [2.2.1](https://github.com/clippingkk/clippingkk-api/compare/2.2.0...2.2.1) (2020-09-27)

### Feat

* **picsum-photos:** migrate picsum-photos to gin routes


<a name="2.2.0"></a>
## [2.2.0](https://github.com/clippingkk/clippingkk-api/compare/2.1.0...2.2.0) (2020-09-26)

### Feat

* **auth:** add wechat login api
* **bind:** add bind api
* **wechat:** add wechat bind mutation


<a name="2.1.0"></a>
## [2.1.0](https://github.com/clippingkk/clippingkk-api/compare/2.0.2...2.1.0) (2020-09-21)

### Feat

* **graphql:** add misc upload api


<a name="2.0.2"></a>
## [2.0.2](https://github.com/clippingkk/clippingkk-api/compare/2.0.1...2.0.2) (2020-09-21)

### Chore

* **release:** update changelog

### Fix

* **model:** fix model init


<a name="2.0.1"></a>
## [2.0.1](https://github.com/clippingkk/clippingkk-api/compare/2.0.0...2.0.1) (2020-09-21)

### Fix

* **db:** try to fix connect issue


<a name="2.0.0"></a>
## [2.0.0](https://github.com/clippingkk/clippingkk-api/compare/1.4.14...2.0.0) (2020-09-20)

### Feat

* **deps:** upgrade deps
* **graphql:** finished api
* **pg:** update pg

### Fix

* **ci:** update ci go version
* **main:** fix main page


<a name="1.4.14"></a>
## [1.4.14](https://github.com/clippingkk/clippingkk-api/compare/1.4.13...1.4.14) (2020-08-04)

### Feat

* **douban:** fetch large image in douban book


<a name="1.4.13"></a>
## [1.4.13](https://github.com/clippingkk/clippingkk-api/compare/1.4.12...1.4.13) (2020-07-28)


<a name="1.4.12"></a>
## [1.4.12](https://github.com/clippingkk/clippingkk-api/compare/1.4.11...1.4.12) (2020-07-28)

### Fix

* **clipping:** fix sql


<a name="1.4.11"></a>
## [1.4.11](https://github.com/clippingkk/clippingkk-api/compare/1.4.10...1.4.11) (2020-07-28)

### Fix

* **book:** fix delete query


<a name="1.4.10"></a>
## [1.4.10](https://github.com/clippingkk/clippingkk-api/compare/1.4.9...1.4.10) (2020-07-28)

### Fix

* **book:** remove duplicated book fetching


<a name="1.4.9"></a>
## [1.4.9](https://github.com/clippingkk/clippingkk-api/compare/1.4.8...1.4.9) (2020-07-28)

### Fix

* **deps:** fix qiniu deps


<a name="1.4.8"></a>
## [1.4.8](https://github.com/clippingkk/clippingkk-api/compare/1.4.7...1.4.8) (2020-07-28)

### Fix

* **deps:** update deps
* **deps:** fix deps


<a name="1.4.7"></a>
## [1.4.7](https://github.com/clippingkk/clippingkk-api/compare/1.4.6...1.4.7) (2020-07-27)

### Fix

* **book:** fix sql error


<a name="1.4.6"></a>
## [1.4.6](https://github.com/clippingkk/clippingkk-api/compare/1.4.5...1.4.6) (2020-07-27)

### Chore

* **deps:** bump github.com/aliyun/alibaba-cloud-sdk-go

### Fix

* **book:** allow empty book
* **book:** filter invalid books
* **deps:** prune deps

### Pull Requests

* Merge pull request [#67](https://github.com/clippingkk/clippingkk-api/issues/67) from clippingkk/dependabot/go_modules/github.com/aliyun/alibaba-cloud-sdk-go-1.61.246


<a name="1.4.5"></a>
## [1.4.5](https://github.com/clippingkk/clippingkk-api/compare/1.4.4...1.4.5) (2020-06-14)

### Fix

* **book:** fix book sql


<a name="1.4.4"></a>
## [1.4.4](https://github.com/clippingkk/clippingkk-api/compare/1.4.3...1.4.4) (2020-06-14)

### Feat

* **book:** add api for update book image


<a name="1.4.3"></a>
## [1.4.3](https://github.com/clippingkk/clippingkk-api/compare/1.4.2...1.4.3) (2020-06-14)

### Feat

* **books:** add limit as params in request


<a name="1.4.2"></a>
## [1.4.2](https://github.com/clippingkk/clippingkk-api/compare/1.4.1...1.4.2) (2020-06-14)

### Perf

* **douban:** remove lock


<a name="1.4.1"></a>
## [1.4.1](https://github.com/clippingkk/clippingkk-api/compare/1.4.0...1.4.1) (2020-06-14)

### Fix

* **book:** fix book fetch


<a name="1.4.0"></a>
## [1.4.0](https://github.com/clippingkk/clippingkk-api/compare/1.3.25...1.4.0) (2020-06-13)

### Feat

* **public:** add cache for public api
* **public:** add public api

### Fix

* **book:** fix sync book response error

### Refactor

* **book:** refactor douban book fetch method


<a name="1.3.25"></a>
## [1.3.25](https://github.com/clippingkk/clippingkk-api/compare/1.3.24...1.3.25) (2020-06-12)

### Fix

* **ci:** fix ci env


<a name="1.3.24"></a>
## [1.3.24](https://github.com/clippingkk/clippingkk-api/compare/1.3.23...1.3.24) (2020-06-12)

### Feat

* **graphql:** add admin permission


<a name="1.3.23"></a>
## [1.3.23](https://github.com/clippingkk/clippingkk-api/compare/1.3.22...1.3.23) (2020-06-12)

### Feat

* **homeless:** 新增 API 去获取无家可归的数目及更新

### Fix

* **cros:** fix cros and disable some function in dev


<a name="1.3.22"></a>
## [1.3.22](https://github.com/clippingkk/clippingkk-api/compare/1.3.21...1.3.22) (2020-06-10)

### Fix

* **book:** fix fetch books args


<a name="1.3.21"></a>
## [1.3.21](https://github.com/clippingkk/clippingkk-api/compare/1.3.20...1.3.21) (2020-06-10)

### Feat

* **books:** 新增书籍批量获取接口
* **config:** add redis pass


<a name="1.3.20"></a>
## [1.3.20](https://github.com/clippingkk/clippingkk-api/compare/1.3.19...1.3.20) (2020-06-08)

### Fix

* **book:** fix book fetcher


<a name="1.3.19"></a>
## [1.3.19](https://github.com/clippingkk/clippingkk-api/compare/1.3.18...1.3.19) (2020-06-07)

### Fix

* **worker:** add delay for douban fetcher


<a name="1.3.18"></a>
## [1.3.18](https://github.com/clippingkk/clippingkk-api/compare/1.3.16...1.3.18) (2020-06-02)

### Chore

* **changelog:** update changelog

### Feat

* **auth:** add created_at and updated_at in user info


<a name="1.3.16"></a>
## [1.3.16](https://github.com/clippingkk/clippingkk-api/compare/1.3.17...1.3.16) (2020-04-19)


<a name="1.3.17"></a>
## [1.3.17](https://github.com/clippingkk/clippingkk-api/compare/1.3.15...1.3.17) (2020-04-19)

### Fix

* **env:** try to fix the fucking tag env


<a name="1.3.15"></a>
## [1.3.15](https://github.com/clippingkk/clippingkk-api/compare/1.3.14...1.3.15) (2020-04-19)

### Fix

* **action:** fix deploy script


<a name="1.3.14"></a>
## [1.3.14](https://github.com/clippingkk/clippingkk-api/compare/1.3.13...1.3.14) (2020-04-19)

### Fix

* **docker:** fix goenv


<a name="1.3.13"></a>
## [1.3.13](https://github.com/clippingkk/clippingkk-api/compare/1.3.12...1.3.13) (2020-04-19)

### Fix

* **action:** fix action


<a name="1.3.12"></a>
## [1.3.12](https://github.com/clippingkk/clippingkk-api/compare/1.3.11...1.3.12) (2020-04-19)

### Fix

* **action:** fix
* **action:** try to fix action


<a name="1.3.11"></a>
## [1.3.11](https://github.com/clippingkk/clippingkk-api/compare/1.3.10...1.3.11) (2020-04-19)


<a name="1.3.10"></a>
## [1.3.10](https://github.com/clippingkk/clippingkk-api/compare/1.3.9...1.3.10) (2020-04-19)

### Fix

* **action:** update ssh key config


<a name="1.3.9"></a>
## [1.3.9](https://github.com/clippingkk/clippingkk-api/compare/1.3.8...1.3.9) (2020-04-19)

### Fix

* **action:** remove legacy config


<a name="1.3.8"></a>
## [1.3.8](https://github.com/clippingkk/clippingkk-api/compare/1.3.7...1.3.8) (2020-04-19)

### Fix

* **action:** fix github action ssh step


<a name="1.3.7"></a>
## [1.3.7](https://github.com/clippingkk/clippingkk-api/compare/1.3.6...1.3.7) (2020-04-19)

### Fix

* **action:** fix action tag


<a name="1.3.6"></a>
## [1.3.6](https://github.com/clippingkk/clippingkk-api/compare/1.3.5...1.3.6) (2020-04-19)

### Feat

* **action:** move to github action due to travis.com migration fail


<a name="1.3.5"></a>
## [1.3.5](https://github.com/clippingkk/clippingkk-api/compare/1.3.4...1.3.5) (2020-04-14)

### Chore

* **deps:** bump github.com/aliyun/alibaba-cloud-sdk-go
* **deps:** bump github.com/sirupsen/logrus from 1.4.2 to 1.5.0

### Feat

* **deps:** update deps

### Fix

* **deps:** fix missing deps

### Pull Requests

* Merge pull request [#21](https://github.com/clippingkk/clippingkk-api/issues/21) from clippingkk/dependabot/go_modules/github.com/sirupsen/logrus-1.5.0
* Merge pull request [#22](https://github.com/clippingkk/clippingkk-api/issues/22) from clippingkk/dependabot/go_modules/github.com/aliyun/alibaba-cloud-sdk-go-1.61.108


<a name="1.3.4"></a>
## [1.3.4](https://github.com/clippingkk/clippingkk-api/compare/1.3.3...1.3.4) (2020-03-22)

### Fix

* **wechat:** fix wechat binding response


<a name="1.3.3"></a>
## [1.3.3](https://github.com/clippingkk/clippingkk-api/compare/1.3.2...1.3.3) (2020-03-15)

### Perf

* **ci:** remove 15 mins delay


<a name="1.3.2"></a>
## [1.3.2](https://github.com/clippingkk/clippingkk-api/compare/1.3.1...1.3.2) (2020-03-15)

### Fix

* **wechat:** fix wechat handler


<a name="1.3.1"></a>
## [1.3.1](https://github.com/clippingkk/clippingkk-api/compare/1.3.0...1.3.1) (2020-03-12)

### Chore

* **changelog:** update changelog

### Fix

* **ci:** fix created_at in ci stage
* **clippings:** fix testcase

### Pull Requests

* Merge pull request [#19](https://github.com/clippingkk/clippingkk-api/issues/19) from clippingkk/fix/clipping


<a name="1.3.0"></a>
## [1.3.0](https://github.com/clippingkk/clippingkk-api/compare/1.2.4...1.3.0) (2020-03-12)

### Fix

* **ci:** mock auth response
* **ci:** fix clipping test
* **ci:** set ci db as clippingkkci
* **clippings:** add created_at to db
* **test:** fix clippings test

### Pull Requests

* Merge pull request [#18](https://github.com/clippingkk/clippingkk-api/issues/18) from clippingkk/fix/ci


<a name="1.2.4"></a>
## [1.2.4](https://github.com/clippingkk/clippingkk-api/compare/1.2.3...1.2.4) (2020-03-05)

### Chore

* **doc:** update changelog

### Fix

* **test:** remove clipping test for now

### Refactor

* **build:** migrate to aliyun docker service


<a name="1.2.3"></a>
## [1.2.3](https://github.com/clippingkk/clippingkk-api/compare/1.2.2...1.2.3) (2020-02-27)

### Fix

* **books:** fix books api


<a name="1.2.2"></a>
## [1.2.2](https://github.com/clippingkk/clippingkk-api/compare/1.2.1...1.2.2) (2020-01-08)

### Fix

* **books:** fix sql error


<a name="1.2.1"></a>
## [1.2.1](https://github.com/clippingkk/clippingkk-api/compare/1.2.0...1.2.1) (2020-01-08)

### Chore

* **release:** 1.2.0

### Feat

* **books:** 分页支持 after 参数
* **mp:** 新增审核用户一小时后取消绑定

### Fix

* **ci:** remove ali utils mock
* **ci:** fix golang version in ci
* **user:** 修复用户注册后 24h 后不确认无法重新注册的问题（删除账户）

### Test

* **auth:** fix auth testcase


<a name="1.2.0"></a>
## [1.2.0](https://github.com/clippingkk/clippingkk-api/compare/1.1.1...1.2.0) (2019-08-08)

### Chore

* **release:** update changlelog

### Feat

* **picsum-photos:** add reverse proxy to picsum photos ([#16](https://github.com/clippingkk/clippingkk-api/issues/16))


<a name="1.1.1"></a>
## [1.1.1](https://github.com/clippingkk/clippingkk-api/compare/1.1.0...1.1.1) (2019-07-27)

### Chore

* **release:** changelog

### Feat

* **mp:** add qrcode request

### Fix

* **mp:** add width as param


<a name="1.1.0"></a>
## [1.1.0](https://github.com/clippingkk/clippingkk-api/compare/v1.0.5...1.1.0) (2019-07-25)

### Feat

* **wechat:** 完成 微信登陆及账户绑定功能


<a name="v1.0.5"></a>
## [v1.0.5](https://github.com/clippingkk/clippingkk-api/compare/v1.0.4...v1.0.5) (2019-07-08)

### Chore

* **release:** release 1.0.4

### Fix

* **version:** fix changelog


<a name="v1.0.4"></a>
## [v1.0.4](https://github.com/clippingkk/clippingkk-api/compare/v1.0.3...v1.0.4) (2019-07-08)

### Fix

* **cd:** fix base image
* **version:** and changelog generator


<a name="v1.0.3"></a>
## [v1.0.3](https://github.com/clippingkk/clippingkk-api/compare/v1.0.2...v1.0.3) (2019-07-08)

### Feat

* **ci:** resolve [#2](https://github.com/clippingkk/clippingkk-api/issues/2) ([#6](https://github.com/clippingkk/clippingkk-api/issues/6))
* **db:** add db migration ([#5](https://github.com/clippingkk/clippingkk-api/issues/5))

### Fix

* **auth:** resolve [#3](https://github.com/clippingkk/clippingkk-api/issues/3) fix auth test ([#7](https://github.com/clippingkk/clippingkk-api/issues/7))
* **cd:** fix new relic ca issue ([#15](https://github.com/clippingkk/clippingkk-api/issues/15))
* **image:** fix [#8](https://github.com/clippingkk/clippingkk-api/issues/8) the upload arg ([#10](https://github.com/clippingkk/clippingkk-api/issues/10))
* **search:** search api return clippings only


<a name="v1.0.2"></a>
## [v1.0.2](https://github.com/clippingkk/clippingkk-api/compare/v1.0.1...v1.0.2) (2019-05-24)

### Feat

* **book:** add book handler
* **book:** add book api
* **book:** add book api so now can request book by user clippings
* **build:** update build command
* **clipping:** update createdAt
* **clipping:** add an api for clipping detail
* **clipping:** 提供入口以修改摘录的书本内容
* **clipping:** add content trim
* **create:** load douban book after create clipping
* **db:** limit max connection
* **docs:** update docs
* **github:** add github oauth
* **github:** add github oauth
* **monitor:** add monitor api
* **nr:** add new relic
* **search:** add search api
* **upload:** add image upload api
* **version:** add param checker
* **version:** add version checker api
* **wechat:** add wechat schema
* **wechat:** add wechat service and update go modules
* **wechat:** add wechat mp support

### Fix

* **api:** fix api response
* **book:** change clipping info by db book
* **book:** fix book rechange api
* **book:** fix douban image migrate
* **clipping:** fix clipping api
* **clipping:** fix clipping model
* **clipping:** fix clipping order
* **clipping:** fix order
* **clipping:** fix clipping detail api
* **clipping:** fix clipping detail api
* **clippings:** add lock for parallel create multip clipping
* **db:** fix db limit
* **db:** fix deps
* **douban:** add douban book api key
* **misc:** fix image upload issue and add search service to root
* **public:** 更换代码地址
* **public:** remove backup sql
* **public:** mark some file as ignore
* **raven:** fix raven error log
* **response:** fix response header
* **schema:** fix schema
* **user:** fix user api
* **user:** change type to match di type cast
* **wechat:** fix wechat service

### Perf

* **cgo:** disable cgo

### Refactor

* **mail:** mock zone method to avoid load zoneinfo.gz


<a name="v1.0.1"></a>
## [v1.0.1](https://github.com/clippingkk/clippingkk-api/compare/v1.0.0...v1.0.1) (2018-11-04)

### Feat

* **404:** add error page
* **auth:** add auth check point
* **docker:** add dockerfile for prod
* **glide:** add glide
* **mail:** add mail section
* **mail:** add mail service
* **make:** add makefile
* **profile:** update profile api
* **profile:** add profile fetch api
* **redis:** add redis as deps

### Fix

* **auth:** fix auth data type
* **config:** fix docker config
* **doc:** add build doc
* **resp:** fix json response

### Refactor

* **app:** refactor app with iris
* **auth:** refactor auth by sqlx and mail service update


<a name="v1.0.0"></a>
## v1.0.0 (2018-09-11)

### Feat

* **auth:** add login logic and testcase
* **clippings:** add multip upload method
* **clippings:** add clippings and comments route
* **db:** add db schema
* **db:** add title in clippings table
* **db:** init with db
* **db:** add comments and collections prototype
* **db:** add users and clippings
* **init:** init project with docker
* **init:** init with rails
* **model:** update user, clipping, comment schema
* **prod:** add prod config
* **revel:** init project with revel
* **test:** add auth handler testcase
* **user:** add user route

### Fix

* **db:** fix db settings and  successfully got data from client
* **db:** fix schema and others
* **db:** fix db issue

### Refactor

* **app:** remove rails
* **handler:** refactor handler to plain golang without any framework
* **http:** refactor http server, remove revel

