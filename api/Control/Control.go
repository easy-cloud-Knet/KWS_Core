package control

import (
	"fmt"
	"net/http"

	virerr "github.com/easy-cloud-Knet/KWS_Core/internal/error"
	httputil "github.com/easy-cloud-Knet/KWS_Core/pkg/httputil"
	"github.com/easy-cloud-Knet/KWS_Core/services/termination"
	"go.uber.org/zap"
)

func (h *Handler) ForceShutDownVM(w http.ResponseWriter, r *http.Request) {
	param := &DomainControlRequest{}
	resp := httputil.ResponseGen[any]("domain number of" + param.UUID + ", Force Shutdown VM")

	if err := httputil.HttpDecoder(r, param); err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error shutting down vm, from forceShutdown vm "))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to decode forceShutdown request", zap.Error(ERR))
		return
	}

	dom, err := h.DomainControl.GetDomain(param.UUID)
	if err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error shutting down vm, retrieving domain"))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to get domain for forceShutdown", zap.String("uuid", param.UUID), zap.Error(ERR))
		return
	}

	if err := termination.DomainTerminatorFactory(dom).TerminateDomain(); err != nil {
		resp.ResponseWriteErr(w, virerr.ErrorJoin(err, fmt.Errorf("error shutting down vm")), http.StatusInternalServerError)
		return
	}

	if err := h.DomainControl.SleepDomain(dom, h.Logger); err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error getting domain status for forceShutdown"))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to sleep domain for forceShutdown", zap.String("uuid", param.UUID), zap.Error(ERR))
		return
	}

	resp.ResponseWriteOK(w, nil)
}

func (h *Handler) DeleteVM(w http.ResponseWriter, r *http.Request) {
	param := &DomainControlRequest{}
	resp := httputil.ResponseGen[any]("Deleting Vm")

	if err := httputil.HttpDecoder(r, param); err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error deleting vm, unparsing HTTP request "))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to decode deleteVM request", zap.Error(ERR))
		return
	}

	domain, err := h.DomainControl.GetDomain(param.UUID)
	if err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error deleting vm, retrieving domain"))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to get domain for deleteVM", zap.String("uuid", param.UUID), zap.Error(ERR))
		return
	}

	// Undefine 뒤에는 libvirt에서 조회할 수 없으므로, 삭제 전에 vCPU를 읽어 둔다.
	vcpu, err := h.DomainControl.DomainVCPU(domain, h.Logger)
	if err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error deleting vm, reading domain resources"))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to read vcpu before deleteVM", zap.String("uuid", param.UUID), zap.Error(ERR))
		return
	}

	if err := termination.DomainDeleterFactory(domain, param.DeletionType, param.UUID).DeleteDomain(); err != nil {
		ERR := virerr.ErrorJoin(err, fmt.Errorf("error deleting vm"))
		resp.ResponseWriteErr(w, ERR, http.StatusInternalServerError)
		h.Logger.Error("failed to delete domain", zap.String("uuid", param.UUID), zap.Error(ERR))
		return
	}

	// libvirt를 다시 조회하지 않고 목록에서 빼고 CPU 집계를 되돌린다.
	h.DomainControl.RemoveDomainWithCPU(domain, param.UUID, vcpu)

	resp.ResponseWriteOK(w, nil)
}
