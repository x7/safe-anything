return redirect(request.json['next'])
return HttpResponseRedirect(request.json['next'])
return redirect(request.args['next'])
return redirect('/home')
