package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/volcengine/vefaas-golang-runtime/events"
	"github.com/volcengine/vefaas-golang-runtime/vefaascontext"
)

func HandleCloudEventRequest(ctx context.Context, ce *events.CloudEvent) (*events.EventResponse, error) {
	// Log incoming request.
	//
	// NOTE: the log here is only for debug purpose. It's recommended to delete those debug/info
	// logs and only print log where error occurs after your business logic is verified and ready to
	// go production, nor the log amount may be too huge.
	fmt.Printf(
		"received cloudevent request, request id: %s, cloudevent type: %q, cloudevent extensions: %s, request data: %s\n",
		vefaascontext.RequestIdFromContext(ctx),
		ce.Type(),
		ce.Extensions(),
		ce.Data(),
	)

	// TODO: write your own bussiness logic.

	return &events.EventResponse{StatusCode: http.StatusOK}, nil
}
