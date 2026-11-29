package servermon_test

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"testing"

	gorilla "github.com/gorilla/websocket"
	"github.com/sourcegraph/jsonrpc2"
	"github.com/stretchr/testify/require"
)

type fakeManagementAPI struct {
	result    func() []player
	closeConn chan struct{}
}

type player struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (f fakeManagementAPI) serveWs(w http.ResponseWriter, r *http.Request) {
	upgrader := gorilla.Upgrader{}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	data, err := json.Marshal(f.result())
	if err != nil {
		log.Printf("marshal: %v\n", err)
		conn.Close()
		return
	}

	if f.closeConn != nil {
		go func() {
			<-f.closeConn
			conn.Close()
		}()
	}

	for {
		var req jsonrpc2.Request
		if err := conn.ReadJSON(&req); err != nil {
			log.Printf("read: %v\n", err)
			conn.Close()
			break
		}

		resp := jsonrpc2.Response{
			ID:     req.ID,
			Result: new(json.RawMessage(data)),
		}

		if err := conn.WriteJSON(resp); err != nil {
			log.Printf("write: %v\n", err)
			conn.Close()
			break
		}
	}
}

func (f fakeManagementAPI) Run(t *testing.T, port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		f.serveWs(w, r)
	})

	s := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	if err := s.ListenAndServe(); err != nil {
		require.NoError(t, err)
	}
}

//func TestServerMonDeletesPodWhenNoPlayers(t *testing.T) {
//	var (
//		podName      = "test-pod"
//		podNamespace = "test-namespace"
//		ctx, cancel  = context.WithTimeout(context.Background(), 5*time.Second)
//		fake         = fakeManagementAPI{
//			result: func() []player {
//				return []player{}
//			},
//		}
//		podDeleterMock = mock.NewMockServermonPodDeleter(t)
//		mon            = servermon.New(
//			slog.New(slog.NewTextHandler(os.Stdout, nil)),
//			servermon.Config{
//				PlayerCountCheckInterval:      2 * time.Second,
//				MCServerManagementAPIEndpoint: "ws://localhost:30749",
//			},
//			podDeleterMock,
//		)
//	)
//
//	_ = os.Setenv("POD_NAME", podName)
//	_ = os.Setenv("POD_NAMESPACE", podNamespace)
//
//	defer cancel()
//
//	podDeleterMock.
//		EXPECT().
//		DeletePod(mocky.Anything, podNamespace, podName).
//		Return(nil)
//
//	go fake.Run(t, 30749)
//	go func() {
//		err := mon.Run(ctx)
//		require.NoError(t, err)
//	}()
//
//	<-ctx.Done()
//}
//
//func TestServerMonKeepsPodWhenPlayersArePresent(t *testing.T) {
//	var (
//		podName      = "test-pod"
//		podNamespace = "test-namespace"
//		ctx, cancel  = context.WithTimeout(context.Background(), 5*time.Second)
//		fake         = fakeManagementAPI{
//			result: func() []player {
//				return []player{
//					{ID: "1", Name: "A"},
//				}
//			},
//		}
//		podDeleterMock = mock.NewMockServermonPodDeleter(t)
//		mon            = servermon.New(
//			slog.New(slog.NewTextHandler(os.Stdout, nil)),
//			servermon.Config{
//				PlayerCountCheckInterval:      2 * time.Second,
//				MCServerManagementAPIEndpoint: "ws://localhost:30748",
//			},
//			podDeleterMock,
//		)
//	)
//
//	_ = os.Setenv("POD_NAME", podName)
//	_ = os.Setenv("POD_NAMESPACE", podNamespace)
//
//	defer cancel()
//
//	go fake.Run(t, 30748)
//	go func() {
//		err := mon.Run(ctx)
//		require.NoError(t, err)
//	}()
//
//	<-ctx.Done()
//
//	podDeleterMock.AssertNotCalled(t, "DeletePod", mocky.Anything, podNamespace, podName)
//}
//
//func TestServerMonExitsWhenManagementAPIUnreachable(t *testing.T) {
//	var (
//		podName      = "test-pod"
//		podNamespace = "test-namespace"
//		ctx, cancel  = context.WithTimeout(context.Background(), 10*time.Second)
//		closeConn    = make(chan struct{})
//		playerCount  = atomic.Int32{}
//		fake         = fakeManagementAPI{
//			result: func() []player {
//				if playerCount.Load() > 0 {
//					return []player{{ID: "1", Name: "A"}}
//				}
//				return []player{}
//			},
//			closeConn: closeConn,
//		}
//		podDeleterMock = mock.NewMockServermonPodDeleter(t)
//		mon            = servermon.New(
//			slog.New(slog.NewTextHandler(os.Stdout, nil)),
//			servermon.Config{
//				PlayerCountCheckInterval:      2 * time.Second,
//				MCServerManagementAPIEndpoint: "ws://localhost:30751",
//			},
//			podDeleterMock,
//		)
//	)
//
//	_ = os.Setenv("POD_NAME", podName)
//	_ = os.Setenv("POD_NAMESPACE", podNamespace)
//	defer cancel()
//
//	podDeleterMock.
//		EXPECT().
//		DeletePod(mocky.Anything, podNamespace, podName).
//		Return(nil)
//
//	go fake.Run(t, 30751)
//
//	go func() {
//		err := mon.Run(ctx)
//		require.NoError(t, err)
//	}()
//
//	playerCount.Store(1)
//	time.Sleep(2 * time.Second)
//	playerCount.Store(0)
//	time.Sleep(200 * time.Millisecond)
//	close(closeConn)
//
//	<-ctx.Done()
//}
