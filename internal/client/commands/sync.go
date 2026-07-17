package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Синхронизировать локальный кеш с сервером",
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, cnf, err := openStore()
			if err != nil {
				return err
			}

			client, err := requireAuth(cnf)
			if err != nil {
				return err
			}
			defer client.Close()

			cache, err := store.LoadCache()
			if err != nil {
				return err
			}

			ctx, cancel := cmdContext(cmd)
			defer cancel()

			changes, err := client.List(ctx, cnf.SyncVersion)
			if err != nil {
				return err
			}

			merged, maxVersion := mergeCache(cache, changes, cnf.SyncVersion)

			cnf.SyncVersion = maxVersion
			if err = store.SaveCache(merged); err != nil {
				return err
			}
			if err = store.SaveConfig(cnf); err != nil {
				return err
			}

			fmt.Printf("синхронизировано: %d изменений, версия %d, всего секретов %d\n",
				len(changes), maxVersion, len(merged))

			return nil
		},
	}
}

func mergeCache(cache, changes models.SecretList, sinceVersion int64) (models.SecretList, int64) {
	byID := make(map[int64]models.Secret, len(cache))
	for _, s := range cache {
		byID[s.ID] = s
	}

	maxVersion := sinceVersion
	for _, s := range changes {
		if s.Version > maxVersion {
			maxVersion = s.Version
		}
		if s.Deleted {
			delete(byID, s.ID)
			continue
		}
		byID[s.ID] = s
	}

	merged := make(models.SecretList, 0, len(byID))
	for _, s := range byID {
		merged = append(merged, s)
	}

	return merged, maxVersion
}
