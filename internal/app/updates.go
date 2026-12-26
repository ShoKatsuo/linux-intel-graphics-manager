package app

import (
	"context"
	"time"

	"graphicsmanager.local/community/internal/adapters/outbound/apt"
	"graphicsmanager.local/community/internal/adapters/outbound/upstream"
	updateusecase "graphicsmanager.local/community/internal/application/updates"
	"graphicsmanager.local/community/internal/catalog"
	domain "graphicsmanager.local/community/internal/domain/updates"
)

func updateComponents(db map[string]string) []domain.Component {
	mediaPackage := "intel-media-va-driver-non-free:amd64"
	if db[mediaPackage] == "" && db["intel-media-va-driver:amd64"] != "" {
		mediaPackage = "intel-media-va-driver:amd64"
	}
	rows := []domain.Component{
		{ID: "mesa", Name: "Mesa", Package: "libgl1-mesa-dri:amd64", Reference: catalog.MesaReference},
		{ID: "vulkan", Name: "Vulkan Loader", Package: "libvulkan1:amd64", Reference: catalog.VulkanReference},
		{ID: "compute", Name: "Intel Compute Runtime", Package: "intel-opencl-icd:amd64", Reference: catalog.ComputeVersion},
		{ID: "media", Name: "Intel Media Driver", Package: mediaPackage, Reference: catalog.MediaVersion},
		{ID: "igc", Name: "Intel Graphics Compiler", Package: "intel-igc-core-2:amd64", Reference: catalog.ComputeIGCVersion},
		{ID: "levelzero", Name: "oneAPI Level Zero (loader)", Package: "libze1:amd64", Reference: catalog.LevelZeroVersion},
		{ID: "gmm", Name: "Intel GmmLib", Package: "libigdgmm12:amd64"},
		{ID: "libva", Name: "LibVA", Package: "libva2:amd64"},
	}
	for i := range rows {
		row := &rows[i]
		row.Installed = db[row.Package]
		switch row.ID {
		case "mesa":
			_, row.Local, _ = currentSourceGraphics()
		case "vulkan":
			_, _, row.Local = currentSourceGraphics()
		case "compute":
			if row.Installed == "" && exists(compute+"/usr") {
				row.Local = catalog.ComputeVersion
			}
		case "levelzero":
			if read(home+"/.local/opt/intel-level-zero/1.36.0/.validated") == "bf1b5e53442cbc062ef1805da0bb5b67e730e779cec8e3a9092e12c734fc726c" && findFile(home+"/.local/opt/intel-level-zero/1.36.0", "libze_loader.so.1") != "" {
				row.Local = "1.36.0"
			}
		case "media":
			if _, v := currentSourceMedia(); v != "" {
				row.Local = v
				break
			}
			if row.Installed == "" && exists(media+"/lib/dri/iHD_drv_video.so") {
				row.Local = catalog.MediaVersion
			}
		}
	}
	return rows
}
func checkDriverVersions(db map[string]string, online bool) domain.Report {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return (updateusecase.Check{Repository: apt.GraphicsRepository{}, Releases: upstream.New()}).Execute(ctx, updateComponents(db), online)
}
func (m *Application) checkUpdates() {
	m.status("Consultando publicaciones oficiales de los controladores…")
	result := checkDriverVersions(installed(), true)
	m.mu.Lock()
	m.r.Updates = result
	for _, row := range result.Components {
		if row.ID == "mesa" {
			if m.r.Packages == nil {
				m.r.Packages = map[string]string{}
			}
			m.r.Packages["Mesa candidato APT"] = row.Candidate
		}
	}
	m.mu.Unlock()
	m.status("Consulta finalizada. El conjunto oficial de cómputo puede analizarse para instalar; Mesa, Vulkan y Media Driver disponen de compilación desde fuentes.")
}
