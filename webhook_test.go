package telego

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/mymmrac/telego/internal/json"
	ta "github.com/mymmrac/telego/telegoapi"
)

func TestBot_UpdatesViaWebhook(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("success", func(t *testing.T) {
		b, err := NewBot(validToken, WithDiscardLogger())
		require.NoError(t, err)

		_, err = b.UpdatesViaWebhook(t.Context(), func(handler WebhookHandler) error {
			return nil
		})
		require.NoError(t, err)
	})

	t.Run("error_webhook_exist", func(t *testing.T) {
		b := &Bot{}

		_, err := b.UpdatesViaWebhook(t.Context(), func(handler WebhookHandler) error {
			return nil
		})
		require.NoError(t, err)

		_, err = b.UpdatesViaWebhook(t.Context(), func(handler WebhookHandler) error {
			return nil
		})
		require.Error(t, err)
	})

	t.Run("error_long_polling_exist", func(t *testing.T) {
		m := newMockedBot(ctrl)

		m.MockRequestConstructor.EXPECT().
			JSONRequest(gomock.Any()).
			Return(data, nil).AnyTimes()

		resp := telegoResponse(t, []Update{
			{UpdateID: 1},
			{UpdateID: 2},
		})
		m.MockAPICaller.EXPECT().
			Call(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(resp, nil).AnyTimes()

		_, err := m.Bot.UpdatesViaLongPolling(t.Context(), nil)
		require.NoError(t, err)

		_, err = m.Bot.UpdatesViaWebhook(t.Context(), func(handler WebhookHandler) error {
			return nil
		})
		require.Error(t, err)
	})

	t.Run("end_to_end", func(t *testing.T) {
		b, err := NewBot(validToken, WithDiscardLogger())
		require.NoError(t, err)

		pushUpdate := make(chan struct{})

		expectedUpdate := Update{
			UpdateID: 1,
			Message:  &Message{Text: "ok"},
		}
		expectedUpdateBytes, err := json.Marshal(expectedUpdate)
		require.NoError(t, err)

		updates, err := b.UpdatesViaWebhook(t.Context(), func(handler WebhookHandler) error {
			go func() {
				<-pushUpdate
				err = handler(t.Context(), expectedUpdateBytes)
				assert.NoError(t, err)
			}()
			return nil
		})
		require.NoError(t, err)

		pushUpdate <- struct{}{}

		select {
		case update, ok := <-updates:
			require.True(t, ok)
			update.ctx = nil
			assert.Equal(t, expectedUpdate, update)
		case <-time.After(timeout):
			t.Fatalf("Timeout")
		}
	})

	t.Run("error_update_after_stop", func(t *testing.T) {
		b, err := NewBot(validToken, WithDiscardLogger())
		require.NoError(t, err)

		ctx, cancel := context.WithCancel(t.Context())

		var webhookHandler WebhookHandler
		updates, err := b.UpdatesViaWebhook(ctx, func(handler WebhookHandler) error {
			webhookHandler = handler
			return nil
		})
		require.NoError(t, err)

		cancel()

		select {
		case _, ok := <-updates:
			require.False(t, ok)
		case <-time.After(timeout):
			t.Fatalf("Timeout")
		}

		assert.NotPanics(t, func() {
			err = webhookHandler(t.Context(), []byte(`{"update_id":1}`))
		})
		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("error_stop_while_sending_update", func(t *testing.T) {
		b, err := NewBot(validToken, WithDiscardLogger())
		require.NoError(t, err)

		ctx, cancel := context.WithCancel(t.Context())

		var webhookHandler WebhookHandler
		_, err = b.UpdatesViaWebhook(ctx, func(handler WebhookHandler) error {
			webhookHandler = handler
			return nil
		}, WithWebhookBuffer(0))
		require.NoError(t, err)

		handlerErr := make(chan error, 1)
		go func() {
			var hErr error
			assert.NotPanics(t, func() {
				hErr = webhookHandler(t.Context(), []byte(`{"update_id":1}`))
			})
			handlerErr <- hErr
		}()

		time.Sleep(time.Millisecond * 10) // Wait for the handler to block on sending
		cancel()

		select {
		case err = <-handlerErr:
			require.ErrorIs(t, err, context.Canceled)
		case <-time.After(timeout):
			t.Fatalf("Timeout")
		}
	})

	t.Run("concurrent_use", func(t *testing.T) {
		const updatesCount = 10

		b, err := NewBot(validToken, WithDiscardLogger())
		require.NoError(t, err)

		var webhookHandler WebhookHandler
		updates, err := b.UpdatesViaWebhook(t.Context(), func(handler WebhookHandler) error {
			webhookHandler = handler
			return nil
		})
		require.NoError(t, err)

		run := make(chan struct{})

		wg := &sync.WaitGroup{}
		for range updatesCount {
			wg.Go(func() {
				<-run
				assert.NoError(t, webhookHandler(t.Context(), []byte(`{"update_id":1}`)))
			})
			wg.Go(func() {
				<-run
				assert.Error(t, webhookHandler(t.Context(), []byte(`invalid`)))
			})
		}

		close(run)
		wg.Wait()

		assert.Len(t, updates, updatesCount)
	})
}

func TestWithWebhookBuffer(t *testing.T) {
	ctx := &webhook{}
	buffer := uint(1)

	err := WithWebhookBuffer(buffer)(nil, ctx)
	require.NoError(t, err)
	assert.Equal(t, buffer, ctx.updateChanBuffer)
}

func TestWithWebhookSet(t *testing.T) {
	ctrl := gomock.NewController(t)
	m := newMockedBot(ctrl)
	ctx := &webhook{}

	m.MockRequestConstructor.EXPECT().JSONRequest(gomock.Any()).Return(&ta.RequestData{
		BodyRaw: []byte{},
	}, nil)

	m.MockAPICaller.EXPECT().Call(gomock.Any(), gomock.Any(), gomock.Any()).Return(&ta.Response{Ok: true}, nil)

	err := WithWebhookSet(t.Context(), &SetWebhookParams{})(m.Bot, ctx)
	require.NoError(t, err)
}
