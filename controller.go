type VolcanoHandler struct {
	Service *VolcanoCallBackService
}


func (h *VolcanoHandler) HandleCallRecordCallback(ctx *gin.Context) {
	
	log.Info("handle callrecord callback start")
	rawBody, err := ctx.GetRawData()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, volcano_dialer.CallbackResp{Result: "fail"})
		return
	}

	var req volcano_dialer.CallRecordCallback
	if err := json.Unmarshal(rawBody, &req); err != nil {
		ctx.JSON(http.StatusBadRequest, volcano_dialer.CallbackResp{Result: "fail"})
		return
	}

	ctxWithTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	lb := sutil.NewLogBuild(ctxWithTimeout, "VolcanoCallRecordCallback")
	lb.Set("raw_body", string(rawBody))


	
	defer func() {
		if lb.IsError() {
			log.Error(lb)
		} else {
			log.Info(lb)
		}
	}()

	// 1. Save or retrieve record
	record, err := h.service.ShowOrSaveRecord(ctxWithTimeout, req)
	if err != nil {
		lb.SetError(fmt.Errorf("save callback record failed: %w", err))
		ctx.JSON(http.StatusOK, volcano_dialer.CallbackResp{Result: "fail"})
		return
	}

	phone := record.CallInfo.Callee
	lb.Set("phone", phone)

	// 2. Get CN data (optional)
	cnData, err := h.service.GetCnDataByPhone(ctxWithTimeout, phone)
	if err != nil {
		lb.Set("cn_lookup_error", err.Error()) // non-fatal
	}
	if cnData == nil {
		lb.Set("warning", fmt.Sprintf("phone %s not found in CN call list", phone))
	}

	// 3. Mark as called if CN exists
	if cnData != nil {
		if err := h.service.MarkCnAsCalled(ctxWithTimeout, phone); err != nil {
			lb.SetError(fmt.Errorf("update called status failed: %w", err))
			ctx.JSON(http.StatusOK, volcano_dialer.CallbackResp{Result: "fail"})
			return
		}
		lb.Set("cn_marked_as_called", true)
	}

	// 4. Build CRM payload
	result := h.service.DetermineCrmResult(record)
	note := h.service.BuildCrmNote(record, cnData)

	// 5. Dispatch to CRM
	crmOK, crmErr := h.service.DispatchToCrm(ctxWithTimeout, phone, note, result)
	if crmErr != nil || !crmOK {
		lb.Set("crm_dispatch_error", crmErr)
		// log.Warn(lb)
		warnLog := lb.Clone().Set("stage", "crm_dispatch").Set("crm_error", crmErr.Error())
		log.Warn(warnLog)
	}

	// Always return success to Volcano to prevent data loss
	ctx.JSON(http.StatusOK, volcano_dialer.CallbackResp{Result: "success"})

}