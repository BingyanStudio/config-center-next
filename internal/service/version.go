package service

import (
	"context"
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"gorm.io/gorm"
)

func GetVersions(ctx context.Context, appID uint, in VersionListInput) ([]model.Version, error) {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return nil, err
	}

	filter, err := versionQuery(in)
	if err != nil {
		return nil, err
	}
	return model.GetVersions(ctx, app.ID, filter)
}

func GetVersion(ctx context.Context, appID, versionID uint) (*model.Version, error) {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return nil, err
	}

	version, err := model.GetApplicationVersionByID(ctx, app.ID, versionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "version not exist"}
	}
	if err != nil {
		return nil, err
	}
	return version, nil
}

func CreateVersion(ctx context.Context, appID uint, in CreateVersionInput) error {
	if err := validateInput(in); err != nil {
		return err
	}

	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return err
	}

	_, err = model.GetApplicationVersionByName(ctx, app.ID, in.Name)
	if err == nil {
		return &Error{Kind: KindConflict, Message: "version already exist"}
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	version := &model.Version{
		ApplicationID: app.ID,
		Name:          in.Name,
		Comment:       in.Comment,
	}
	if in.FromVersionID == nil {
		err = model.CreateVersion(ctx, version)
	} else {
		oldVersion, lookupErr := model.GetApplicationVersionByID(ctx, app.ID, *in.FromVersionID)
		if errors.Is(lookupErr, gorm.ErrRecordNotFound) {
			return &Error{Kind: KindNotFound, Message: "old version not exist"}
		}
		if lookupErr != nil {
			return lookupErr
		}
		err = model.CreateVersionFromOld(ctx, version, oldVersion)
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return &Error{Kind: KindConflict, Message: "version already exist", Cause: err}
	}
	if err != nil {
		return err
	}

	model.TouchApplicationUpdatedAt(ctx, app.ID)
	return nil
}

func UpdateVersion(ctx context.Context, appID, versionID uint, in UpdateVersionInput) error {
	if err := validateInput(in); err != nil {
		return err
	}

	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return err
	}

	version, err := model.GetApplicationVersionByID(ctx, app.ID, versionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "version not exist"}
	}
	if err != nil {
		return err
	}

	if in.Name.Set && in.Name.Value != version.Name {
		_, err := model.GetApplicationVersionByName(ctx, app.ID, in.Name.Value)
		if err == nil {
			return &Error{Kind: KindConflict, Message: "version already exist"}
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}

	updates := make(map[string]any)
	if in.Name.Set {
		updates["name"] = in.Name.Value
	}
	if in.Comment.Set {
		updates["comment"] = in.Comment.Value
	}
	if err := model.UpdateVersion(ctx, app.ID, version.ID, updates); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return &Error{Kind: KindConflict, Message: "version already exist", Cause: err}
		}
		return err
	}

	model.TouchApplicationUpdatedAt(ctx, app.ID)
	return nil
}

func DeleteVersion(ctx context.Context, appID, versionID uint) error {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return err
	}

	version, err := model.GetApplicationVersionByID(ctx, app.ID, versionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "version not exist"}
	}
	if err != nil {
		return err
	}

	wasCurrent := app.CurrentVersionID != nil && *app.CurrentVersionID == version.ID
	if err := model.DeleteVersion(ctx, app.ID, version.ID); err != nil {
		return err
	}

	model.TouchApplicationUpdatedAt(ctx, app.ID)
	if wasCurrent {
		go event.PublishAppDeleted(app.Name)
	}
	return nil
}
