package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/volcengine/vefaas-golang-runtime/events"
	"github.com/volcengine/vefaas-golang-runtime/vefaascontext"
)

func HandleHttpRequest(ctx context.Context, r *events.HTTPRequest) (*events.EventResponse, error) {
	// Log incoming request.
	//
	// NOTE: the log here is only for debug purpose. It's recommended to delete those debug/info
	// logs and only print log where error occurs after your business logic is verified and ready to
	// go production, nor the log amount may be too huge.
	fmt.Printf(
		"received http request: %s %s, request id: %s\n",
		r.HTTPMethod,
		r.Path,
		vefaascontext.RequestIdFromContext(ctx),
	)

	// TODO: write your own bussiness logic.

	body, _ := json.Marshal(map[string]string{"message": "Hello veFaaS!"})
	return &events.EventResponse{
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: body,
	}, nil
}
