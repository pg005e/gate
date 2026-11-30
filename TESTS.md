# Tests index

Spec requirement → test function. One row per test **function**; table-driven
subtests share their parent's row. Rows are added when the test is written.

| Spec | Test | Package |
|------|------|---------|
| 00 clock | `TestFake_AdvanceFiresWaiters` | `internal/clock` |
| 00 clock | `TestFake_AfterNonPositiveFiresImmediately` | `internal/clock` |
| 00 clock | `TestFake_NowTracksAdvance` | `internal/clock` |
| 00 clock | `TestFake_ConcurrentRegistration` | `internal/clock` |
| 00 http | `TestHealthz_200AndRequestID` | `internal/httpapi` |
| 00 http | `TestRequestID_EchoesIncoming` | `internal/httpapi` |
| 00 http | `TestRequestID_GeneratesWhenMissing` | `internal/httpapi` |
| 03 http | `TestRecover_PanicReturns500` | `internal/httpapi` |
| 03 http | `TestLogging_RecordsStatusAndRequestID` | `internal/httpapi` |
| 03 http | `TestStatusFor` | `internal/httpapi` |
| 03 http | `TestWriteError_TimeoutSetsRetryAfter` | `internal/httpapi` |
| 03 http | `TestWriteError_UnknownDoesNotLeak` | `internal/httpapi` |
| 00 migrations | `TestUpFiles_SortedAndFiltered` | `migrations` |
| 00 migrations | `TestFS_IsReadable` | `migrations` |
| 00 testutil | `TestPostgres_StartsAndPings` (integration) | `internal/testutil` |
