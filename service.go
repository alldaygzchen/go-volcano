type VolcanoCallBackService struct {
	CnRepo *repository.CnCallRepository
}


// func NewVolcanoCallBackService((cnRepo *repository.CnCallRepository) *VolcanoCallBackService {
//     return &VolcanoCallBackService{
//         cnRepo: cnRepo, // ← created ONCE
//     }
// }


func (s *VolcanoCallBackService) GetCnDataByPhone(ctx context.Context, phone string) (*repository.CnData, error) {
	
	// cnRepo := repository.NewCnCallRepository()
	// found, err := cnRepo.FindByPhone(ctx, phone)
	found, err := s.CnRepo.FindByPhone(ctx, phone)
	if err != nil {
		if strings.Contains(err.Error(), "no documents in result") {
			return nil, nil // Not found is not an error
		}
		return nil, fmt.Errorf("find CnData by phone failed: %w", err)
	}
	return found, nil
}

func (s *VolcanoCallBackService)MarkCnAsCalled(ctx context.Context, phone string) error {
	// cnRepo := repository.NewCnCallRepository()
	// return cnRepo.UpdateCalledByPhone(ctx, phone, true)
	// return repository.SharedCnCallRepo.UpdateCalledByPhone(ctx, phone, true)
	return s.CnRepo.UpdateCalledByPhone(ctx, phone, true)
}

func (s *VolcanoCallBackService) DetermineCrmResult(record *repository.CallRecordCallback) int {
	grading := record.GradingInfo.Grading
	validGradings := map[string]bool{"A": true, "C": true}

	result := 1
	for _, item := range record.ExtractInfo {
		if item.Key == "experience_class_scheduled" && item.Value == "true" && validGradings[grading] {
			return 2
		}
	}
	return result
}

func (s *VolcanoCallBackService) BuildCrmNote(record *repository.CallRecordCallback, cnData *repository.CnData) string {
	var note strings.Builder

	// Add extracted info
	for _, item := range record.ExtractInfo {
		switch item.Key {
		case "beizhu":
			note.WriteString("備註：" + item.Value + "；")
		case "user_attitude":
			note.WriteString("用戶態度：" + item.Value + "；")
		}
	}

	// Add CN data info
	if cnData != nil {
		if cnData.Name != nil && *cnData.Name != "" {
			note.WriteString("姓名：" + *cnData.Name + "；")
		} else {
			note.WriteString("姓名：CN名單；")
		}

		if cnData.Birthday != nil && !cnData.Birthday.IsZero() {
			note.WriteString("生日：" + cnData.Birthday.Format("2006-01-02") + "；")
		}

		if cnData.Gender != nil && *cnData.Gender != "" {
			note.WriteString("性別：" + *cnData.Gender + "；")
		}
	} else {
		note.WriteString("姓名：CN名單；")
	}

	// Trim trailing "；"
	noteStr := note.String()
	return strings.TrimSuffix(noteStr, "；")
}

func (s *VolcanoCallBackService) DispatchToCrm(ctx context.Context, phone, note string, result int) (bool, error) {
	resp, err := client.AiDemoRosterDispatch(&client.AiDemoRosterDispatchRequest{
		Phone:  phone,
		Note:   note,
		Result: result,
	})
	if err != nil {
		return false, fmt.Errorf("CRM dispatch failed: %w", err)
	}
	if resp.Status != 200 {
		return false, fmt.Errorf("CRM returned non-200 status: %d", resp.Status)
	}
	return true, nil
}