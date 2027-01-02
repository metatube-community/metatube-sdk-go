package route

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/metatube-community/metatube-sdk-go/engine"
	"github.com/metatube-community/metatube-sdk-go/engine/providerid"
	"github.com/metatube-community/metatube-sdk-go/model"
)

func getRedirect(app *engine.Engine, typ infoType) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Take the pid from the escaped path, so its ID is unescaped only once.
		s := strings.TrimPrefix(c.Request.URL.EscapedPath(), strings.TrimSuffix(c.FullPath(), "*pid"))
		if strings.Contains(s, "/") {
			abortWithStatusMessage(c, http.StatusBadRequest, providerid.ErrInvalidProviderID)
			return
		}
		pid, err := providerid.Parse(s)
		if err != nil {
			abortWithStatusMessage(c, http.StatusBadRequest, err)
			return
		}

		var homepage string
		switch typ {
		case actorInfoType:
			var info *model.ActorInfo
			if info, err = app.GetActorInfoByProviderID(pid, true); err == nil {
				homepage = info.Homepage
			}
		case movieInfoType:
			var info *model.MovieInfo
			if info, err = app.GetMovieInfoByProviderID(pid, true); err == nil {
				homepage = info.Homepage
			}
		default:
			panic("invalid info/metadata type")
		}
		if err != nil {
			abortWithError(c, err)
			return
		}

		c.Redirect(http.StatusTemporaryRedirect, homepage)
	}
}
