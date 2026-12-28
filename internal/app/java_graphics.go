package app

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Execute only the bundled JVM identified through validated Toolbox product
// metadata. Use a fresh source file and home; never open the user's projects.
const javaGraphicsSource = `import java.awt.*;
import java.awt.image.*;
class GraphicsProbe {
 public static void main(String[] args) {
  if (GraphicsEnvironment.isHeadless()) {System.out.println("IGM_JAVA_NO_DISPLAY"); return;}
  GraphicsConfiguration cfg=GraphicsEnvironment.getLocalGraphicsEnvironment().getDefaultScreenDevice().getDefaultConfiguration();
  VolatileImage img=cfg.createCompatibleVolatileImage(32,32,Transparency.OPAQUE);
  try {
   for(int i=0;i<5;i++) {
    if(img.validate(cfg)==VolatileImage.IMAGE_INCOMPATIBLE) break;
    Graphics2D g=img.createGraphics();try{g.setColor(Color.RED);g.fillRect(0,0,32,32);}finally{g.dispose();}
    Toolkit.getDefaultToolkit().sync();BufferedImage snapshot=img.getSnapshot();
    if(img.contentsLost()) continue;
    if((snapshot.getRGB(8,8)&0xffffff)!=0xff0000){System.out.println("IGM_JAVA_BAD_PIXEL");return;}
    System.out.println(img.getCapabilities().isAccelerated()?"IGM_JAVA_ACCELERATED":"IGM_JAVA_SOFTWARE");return;
   }
   System.out.println("IGM_JAVA_UNVERIFIED");
  }finally{img.flush();}
 }
}`

func toolboxJava(a appInstance, desks []graphicsDesktop, userHome string) string {
	if a.runtime != "Sistema" || a.app.name != "Android Studio" {
		return ""
	}
	base := filepath.Join(userHome, ".local/share/JetBrains/Toolbox/apps")
	base, e := filepath.EvalSymlinks(base)
	if e != nil {
		return ""
	}
	var found string
	for _, d := range desks {
		if d.id != "toolbox:AI" || !filepath.IsAbs(d.executablePath) {
			continue
		}
		root, e := filepath.EvalSymlinks(filepath.Dir(filepath.Dir(d.executablePath)))
		if e != nil || !underIconRoot(root, base) {
			continue
		}
		java, e := filepath.EvalSymlinks(filepath.Join(root, "jbr/bin/java"))
		if e != nil || !underIconRoot(java, root) {
			continue
		}
		st, e := os.Stat(java)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 || st.Mode().Perm()&0022 != 0 {
			continue
		}
		owner, ok := st.Sys().(*syscall.Stat_t)
		if !ok || (owner.Uid != uint32(os.Geteuid()) && owner.Uid != 0) {
			continue
		}
		if found != "" && found != java {
			return ""
		}
		found = java
	}
	return found
}
func javaGraphicsResult(out string, err error) HealthCheck {
	r := healthResult(healthSkip, "No se pudo completar la prueba gráfica aislada de Java.", "")
	if err == nil {
		for _, l := range strings.Split(out, "\n") {
			switch strings.TrimSpace(l) {
			case "IGM_JAVA_ACCELERATED":
				r = healthResult(healthInfo, "Java dibujó y verificó píxeles en una superficie que informa aceleración. No demuestra la GPU concreta ni el funcionamiento del IDE.", "Java AWT / VolatileImage")
			case "IGM_JAVA_SOFTWARE":
				r = healthResult(healthInfo, "Java dibujó correctamente, pero la superficie no informó aceleración.", "Java AWT / VolatileImage")
			case "IGM_JAVA_BAD_PIXEL":
				r = healthResult(healthInfo, "La prueba aislada de Java obtuvo píxeles incorrectos; el IDE no se ha validado.", "Java AWT / VolatileImage")
			}
		}
	}
	r.Name = "Entorno gráfico Java del IDE"
	return r
}
func (m *Application) healthToolboxJava(a appInstance, desks []graphicsDesktop) HealthCheck {
	java := toolboxJava(a, desks, home)
	if java == "" {
		r := healthResult(healthSkip, "No se encontró un entorno Java integrado inequívoco para el IDE.", "")
		r.Name = "Entorno gráfico Java del IDE"
		return r
	}
	dir, e := os.MkdirTemp("", "igm-java-")
	if e != nil {
		return javaGraphicsResult("", e)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "GraphicsProbe.java")
	if e = os.WriteFile(path, []byte(javaGraphicsSource), 0600); e != nil {
		return javaGraphicsResult("", e)
	}
	out, e := isolatedProbe(java, "-Duser.home="+dir, "-Djava.io.tmpdir="+dir, path)
	m.log(out)
	return javaGraphicsResult(out, e)
}
